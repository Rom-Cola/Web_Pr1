package main

import (
	"fmt"
	"html/template"
	"math"
	"net/http"
	"strconv"
)

type CalculationResult struct {
	ShowTask1 bool
	Task1     Task1Data
	ShowTask2 bool
	Task2     Task2Data
}

type Task1Data struct {
	KRS, KRG                                               float64
	HC, CC, SC, NC, OC, AC                                 float64
	HG, CG, SG, NG, OG                                     float64
	LowerHeatingWorking, LowerHeatingDry, LowerHeatingComb float64
}

type Task2Data struct {
	CP, HP, OP, SP, AP, VP float64
	LowerHeatingWorking    float64
}

const htmlTemplate = `
<!DOCTYPE html>
<html lang="uk">
<head>
    <meta charset="UTF-8">
    <title>Енергетичний калькулятор | ПР1</title>
    <style>
        :root {
            --primary: #4f46e5;
            --bg: #f8fafc;
            --card-bg: #ffffff;
            --text: #1e293b;
            --accent: #6366f1;
        }
        body { font-family: 'Segoe UI', Tahoma, Geneva, Verdana, sans-serif; background-color: var(--bg); color: var(--text); line-height: 1.6; margin: 0; padding: 20px; }
        .container { max-width: 900px; margin: 0 auto; }
        .card { background: var(--card-bg); padding: 30px; border-radius: 12px; box-shadow: 0 4px 6px -1px rgba(0,0,0,0.1); margin-bottom: 30px; }
        h1 { text-align: center; color: var(--primary); margin-bottom: 40px; }
        h2 { border-bottom: 2px solid var(--bg); padding-bottom: 10px; color: var(--primary); }
        .grid-form { display: grid; grid-template-columns: repeat(auto-fit, minmax(200px, 1fr)); gap: 15px; margin-bottom: 20px; }
        .input-group { display: flex; flex-direction: column; }
        label { font-size: 0.9rem; font-weight: 600; margin-bottom: 5px; }
        input { padding: 8px 12px; border: 1px solid #cbd5e1; border-radius: 6px; font-size: 1rem; }
        button { background: var(--primary); color: white; border: none; padding: 12px 24px; border-radius: 6px; cursor: pointer; font-weight: bold; transition: background 0.3s; }
        button:hover { background: var(--accent); }
        .result-box { background: #f1f5f9; padding: 20px; border-radius: 8px; border-left: 4px solid var(--primary); margin-top: 20px; }
        .res-grid { display: grid; grid-template-columns: 1fr 1fr; gap: 10px; font-family: monospace; }
        hr { border: 0; height: 1px; background: #e2e8f0; margin: 40px 0; }
    </style>
</head>
<body>
    <div class="container">
        <h1>Калькулятор складу палива та теплоти згоряння</h1>

        <!-- Завдання 1 -->
        <div class="card">
            <h2>1. Тверде та рідке паливо</h2>
            <form method="POST" action="/calc1">
                <div class="grid-form">
                    <div class="input-group"><label>H<sup>P</sup> (%)</label><input type="number" step="0.01" name="hp" value="3.4"></div>
                    <div class="input-group"><label>C<sup>P</sup> (%)</label><input type="number" step="0.01" name="cp" value="70.6"></div>
                    <div class="input-group"><label>S<sup>P</sup> (%)</label><input type="number" step="0.01" name="sp" value="2.7"></div>
                    <div class="input-group"><label>N<sup>P</sup> (%)</label><input type="number" step="0.01" name="np" value="1.2"></div>
                    <div class="input-group"><label>O<sup>P</sup> (%)</label><input type="number" step="0.01" name="op" value="1.9"></div>
                    <div class="input-group"><label>W<sup>P</sup> (%)</label><input type="number" step="0.01" name="wp" value="5.0"></div>
                    <div class="input-group"><label>A<sup>P</sup> (%)</label><input type="number" step="0.01" name="ap" value="15.2"></div>
                </div>
                <button type="submit">Обчислити склад та ТЗ</button>
            </form>

            {{if .ShowTask1}}
            <div class="result-box">
                <h3>Результати:</h3>
                <div class="res-grid">
                    <span>Коеф. сухої маси (K<sub>RS</sub>):</span> <strong>{{printf "%.4f" .Task1.KRS}}</strong>
                    <span>Коеф. горючої маси (K<sub>RG</sub>):</span> <strong>{{printf "%.4f" .Task1.KRG}}</strong>
                </div>
                <h4>Склад сухої маси (%):</h4>
                <p>H<sup>C</sup>: {{printf "%.2f" .Task1.HC}}; C<sup>C</sup>: {{printf "%.2f" .Task1.CC}}; S<sup>C</sup>: {{printf "%.2f" .Task1.SC}}; N<sup>C</sup>: {{printf "%.2f" .Task1.NC}}; O<sup>C</sup>: {{printf "%.2f" .Task1.OC}}; A<sup>C</sup>: {{printf "%.2f" .Task1.AC}}</p>
                <h4>Склад горючої маси (%):</h4>
                <p>H<sup>G</sup>: {{printf "%.2f" .Task1.HG}}; C<sup>G</sup>: {{printf "%.2f" .Task1.CG}}; S<sup>G</sup>: {{printf "%.2f" .Task1.SG}}; N<sup>G</sup>: {{printf "%.2f" .Task1.NG}}; O<sup>G</sup>: {{printf "%.2f" .Task1.OG}}</p>
                <h4>Нижча теплота згоряння (МДж/кг):</h4>
                <div class="res-grid">
                    <span>Робоча:</span> <strong>{{printf "%.4f" .Task1.LowerHeatingWorking}}</strong>
                    <span>Суха:</span> <strong>{{printf "%.4f" .Task1.LowerHeatingDry}}</strong>
                    <span>Горюча:</span> <strong>{{printf "%.4f" .Task1.LowerHeatingComb}}</strong>
                </div>
            </div>
            {{end}}
        </div>

        <!-- Завдання 2 -->
        <div class="card">
            <h2>2. Перерахунок мазуту (на робочу масу)</h2>
            <form method="POST" action="/calc2">
                <div class="grid-form">
                    <div class="input-group"><label>C<sup>Г</sup> (%)</label><input type="number" step="0.01" name="cg" value="85.5"></div>
                    <div class="input-group"><label>H<sup>Г</sup> (%)</label><input type="number" step="0.01" name="hg" value="11.2"></div>
                    <div class="input-group"><label>O<sup>Г</sup> (%)</label><input type="number" step="0.01" name="og" value="0.8"></div>
                    <div class="input-group"><label>S<sup>Г</sup> (%)</label><input type="number" step="0.01" name="sg" value="2.5"></div>
                    <div class="input-group"><label>Q<sub>i</sub><sup>daf</sup> (МДж/кг)</label><input type="number" step="0.01" name="qdaf" value="40.4"></div>
                    <div class="input-group"><label>W<sup>P</sup> (%)</label><input type="number" step="0.01" name="wp" value="2.0"></div>
                    <div class="input-group"><label>A<sup>d</sup> (%)</label><input type="number" step="0.01" name="ad" value="0.15"></div>
                </div>
                <button type="submit">Перерахувати склад мазуту</button>
            </form>

            {{if .ShowTask2}}
            <div class="result-box">
                <h3>Склад робочої маси мазуту:</h3>
                <div class="res-grid">
                    <span>C<sup>P</sup>:</span> <strong>{{printf "%.2f" .Task2.CP}}%</strong>
                    <span>H<sup>P</sup>:</span> <strong>{{printf "%.2f" .Task2.HP}}%</strong>
                    <span>O<sup>P</sup>:</span> <strong>{{printf "%.2f" .Task2.OP}}%</strong>
                    <span>S<sup>P</sup>:</span> <strong>{{printf "%.2f" .Task2.SP}}%</strong>
                    <span>A<sup>P</sup>:</span> <strong>{{printf "%.2f" .Task2.AP}}%</strong>
                    <span>V<sup>P</sup>:</span> <strong>{{printf "%.2f" .Task2.VP}} мг/кг</strong>
                </div>
                <h4 style="margin-top:15px">Нижча теплота згоряння (робоча):</h4>
                <p style="font-size:1.2rem; color:var(--primary)"><strong>{{printf "%.2f" .Task2.LowerHeatingWorking}} МДж/кг</strong></p>
            </div>
            {{end}}
        </div>
    </div>
</body>
</html>
`

var tmpl = template.Must(template.New("main").Parse(htmlTemplate))

func round(val float64, precision int) float64 {
	ratio := math.Pow(10, float64(precision))
	return math.Round(val*ratio) / ratio
}

func getFloat(r *http.Request, key string) float64 {
	val, _ := strconv.ParseFloat(r.FormValue(key), 64)
	return val
}

func indexHandler(w http.ResponseWriter, r *http.Request) {
	tmpl.Execute(w, CalculationResult{})
}

func calcTask1(w http.ResponseWriter, r *http.Request) {
	r.ParseForm()

	hp := getFloat(r, "hp")
	cp := getFloat(r, "cp")
	sp := getFloat(r, "sp")
	np := getFloat(r, "np")
	op := getFloat(r, "op")
	wp := getFloat(r, "wp")
	ap := getFloat(r, "ap")

	// Коефіцієнти переходу
	krs := 100 / (100 - wp)
	krg := 100 / (100 - wp - ap)

	// Нижча теплота згоряння (формула Менделєєва) в кДж, переводимо в МДж
	qrh_mj := (339*cp + 1030*hp - 108.8*(op-sp) - 25*wp) / 1000

	data := Task1Data{
		KRS: krs,
		KRG: krg,
		// Суха маса
		HC: hp * krs, CC: cp * krs, SC: sp * krs, NC: np * krs, OC: op * krs, AC: ap * krs,
		// Горюча маса
		HG: hp * krg, CG: cp * krg, SG: sp * krg, NG: np * krg, OG: op * krg,
		// Теплота
		LowerHeatingWorking: qrh_mj,
		LowerHeatingDry:     (qrh_mj + 0.025*wp) * krs,
		LowerHeatingComb:    (qrh_mj + 0.025*wp) * krg,
	}

	tmpl.Execute(w, CalculationResult{ShowTask1: true, Task1: data})
}

func calcTask2(w http.ResponseWriter, r *http.Request) {
	r.ParseForm()

	cg := getFloat(r, "cg")
	hg := getFloat(r, "hg")
	og := getFloat(r, "og")
	sg := getFloat(r, "sg")
	qdaf := getFloat(r, "qdaf")
	wp := getFloat(r, "wp")
	ad := getFloat(r, "ad")
	const vCombust = 333.3

	// Множник для переходу від горючої до робочої маси
	// (100 - Wp - Ap) / 100
	// Але Ap = Ad * (100 - Wp) / 100
	ap := ad * (100 - wp) / 100
	factor := (100 - wp - ap) / 100

	data := Task2Data{
		CP:                  cg * factor,
		HP:                  hg * factor,
		OP:                  og * factor,
		SP:                  sg * factor,
		AP:                  ap,
		VP:                  vCombust * (100 - wp) / 100, // Перерахунок ванадію з сухої на робочу
		LowerHeatingWorking: qdaf*factor - 0.025*wp,
	}

	tmpl.Execute(w, CalculationResult{ShowTask2: true, Task2: data})
}

func main() {
	http.HandleFunc("/", indexHandler)
	http.HandleFunc("/calc1", calcTask1)
	http.HandleFunc("/calc2", calcTask2)

	fmt.Println("Сервер запущено: http://localhost:8080")
	http.ListenAndServe(":8080", nil)
}
