package main

import (
	"fmt"
	"html/template"
	"math"
	"net/http"
	"strconv"
)

func indexHandler(w http.ResponseWriter, r *http.Request) {
	tmpl := template.Must(template.ParseFiles("templates/index.html"))
	tmpl.Execute(w, nil)
}

func calculateHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	r.ParseForm()

	// Пункт 1
	ik, _ := strconv.ParseFloat(r.FormValue("ik"), 64)
	tf, _ := strconv.ParseFloat(r.FormValue("tf"), 64)
	tp, _ := strconv.ParseFloat(r.FormValue("tp"), 64)
	sm, _ := strconv.ParseFloat(r.FormValue("sm"), 64)
	tm, _ := strconv.ParseFloat(r.FormValue("tm"), 64)
	unom, _ := strconv.ParseFloat(r.FormValue("unom"), 64)

	// Пункт 2
	sk, _ := strconv.ParseFloat(r.FormValue("sk"), 64)
	ucn, _ := strconv.ParseFloat(r.FormValue("ucn"), 64)
	uk, _ := strconv.ParseFloat(r.FormValue("uk"), 64)
	snomt, _ := strconv.ParseFloat(r.FormValue("snomt"), 64)

	// Пункт 3
	rcn, _ := strconv.ParseFloat(r.FormValue("rcn"), 64)
	xcn, _ := strconv.ParseFloat(r.FormValue("xcn"), 64)
	rcmin, _ := strconv.ParseFloat(r.FormValue("rcmin"), 64)
	xcmin, _ := strconv.ParseFloat(r.FormValue("xcmin"), 64)

	// Константи
	const (
		jek   = 1.4  // Густина струму, А/мм²
		ukmax = 11.1 // Максимальна напруга КЗ, %
		uvn   = 115  // Напруга вищої сторони, кВ
		unn   = 11   // Напруга нижчої сторони, кВ
		rl    = 7.91 // Активний опір лінії, Ом
		xl    = 4.49 // Реактивний опір лінії, Ом
	)

	// Пункт 1 - розрахунки
	im := (sm / 2) / (math.Sqrt(3) * unom) // Розрахунковий струм для норм режиму
	impa := 2 * im                         // Розрахунковий струм для післяаварійного режиму
	sek := im / jek                        // Економічний переріз

	// Пункт 2 - розрахунки
	xc := math.Pow(ucn, 2) / sk
	xt := (uk / 100) * (math.Pow(ucn, 2) / snomt)
	xsum := xc + xt
	ip0 := ucn / (math.Sqrt(3) * xsum)

	// Пункт 3 - розрахунки
	xt2 := (ukmax * math.Pow(uvn, 2)) / (100 * snomt)

	// Опори на шинах 10 кВ, приведені до 110 кВ
	xh := xcn + xt2
	zh := math.Sqrt(math.Pow(rcn, 2) + math.Pow(xh, 2))
	xhmin := xcmin + xt2
	zhmin := math.Sqrt(math.Pow(rcmin, 2) + math.Pow(xhmin, 2))

	// Струми КЗ на шинах 10 кВ, приведені до 110 кВ
	ih3 := (uvn * 1000) / (math.Sqrt(3) * zh)
	ih2 := ih3 * (math.Sqrt(3) / 2)
	ihmin3 := (uvn * 1000) / (math.Sqrt(3) * zhmin)
	ihmin2 := ihmin3 * (math.Sqrt(3) / 2)

	// Коефіцієнт приведення
	kpr := math.Pow(unn, 2) / math.Pow(uvn, 2)

	// Опори на шинах 10 кВ (дійсні)
	rhn := rcn * kpr
	xhn := xh * kpr
	zhn := math.Sqrt(math.Pow(rhn, 2) + math.Pow(xhn, 2))
	rhnmin := rcmin * kpr
	xhnmin := xhmin * kpr
	zhnmin := math.Sqrt(math.Pow(rhnmin, 2) + math.Pow(xhnmin, 2))

	// Дійсні струми КЗ на шинах 10 кВ
	ihn3 := (unn * 1000) / (math.Sqrt(3) * zhn)
	ihn2 := ihn3 * (math.Sqrt(3) / 2)
	ihnmin3 := (unn * 1000) / (math.Sqrt(3) * zhnmin)
	ihnmin2 := ihnmin3 * (math.Sqrt(3) / 2)

	// Опори в точці 10
	rsumn := rl + rhn
	xsumn := xl + xhn
	zsumn := math.Sqrt(math.Pow(rsumn, 2) + math.Pow(xsumn, 2))
	rsumnmin := rl + rhnmin
	xsumnmin := xl + xhnmin
	zsumnmin := math.Sqrt(math.Pow(rsumnmin, 2) + math.Pow(xsumnmin, 2))

	// Струми КЗ в точці 10
	iln3 := (unn * 1000) / (math.Sqrt(3) * zsumn)
	iln2 := iln3 * (math.Sqrt(3) / 2)
	ilnmin3 := (unn * 1000) / (math.Sqrt(3) * zsumnmin)
	ilnmin2 := ilnmin3 * (math.Sqrt(3) / 2)

	// Результати
	results := map[string]string{
		// Пункт 1
		"im":   formatFloat(im, 2),
		"impa": formatFloat(impa, 2),
		"sek":  formatFloat(sek, 2),

		// Пункт 2
		"xc":   formatFloat(xc, 2),
		"xt":   formatFloat(xt, 2),
		"xsum": formatFloat(xsum, 2),
		"ip0":  formatFloat(ip0, 2),

		// Пункт 3
		"xt2":   formatFloat(xt2, 2),
		"xh":    formatFloat(xh, 2),
		"zh":    formatFloat(zh, 2),
		"xhmin": formatFloat(xhmin, 2),
		"zhmin": formatFloat(zhmin, 2),

		"ih3":    formatFloat(ih3, 2),
		"ih2":    formatFloat(ih2, 2),
		"ihmin3": formatFloat(ihmin3, 2),
		"ihmin2": formatFloat(ihmin2, 2),

		"rhn":    formatFloat(rhn, 2),
		"xhn":    formatFloat(xhn, 2),
		"zhn":    formatFloat(zhn, 2),
		"rhnmin": formatFloat(rhnmin, 2),
		"xhnmin": formatFloat(xhnmin, 2),
		"zhnmin": formatFloat(zhnmin, 2),

		"ihn3":    formatFloat(ihn3, 2),
		"ihn2":    formatFloat(ihn2, 2),
		"ihnmin3": formatFloat(ihnmin3, 2),
		"ihnmin2": formatFloat(ihnmin2, 2),

		"rsumn":    formatFloat(rsumn, 2),
		"xsumn":    formatFloat(xsumn, 2),
		"zsumn":    formatFloat(zsumn, 2),
		"rsumnmin": formatFloat(rsumnmin, 2),
		"xsumnmin": formatFloat(xsumnmin, 2),
		"zsumnmin": formatFloat(zsumnmin, 2),

		"iln3":    formatFloat(iln3, 2),
		"iln2":    formatFloat(iln2, 2),
		"ilnmin3": formatFloat(ilnmin3, 2),
		"ilnmin2": formatFloat(ilnmin2, 2),
	}

	// Використовуємо всі змінні (щоб уникнути помилки компілятора)
	_, _, _, _ = ik, tf, tp, tm

	// Повертаємо HTML з результатами
	tmpl := template.Must(template.ParseFiles("templates/result.html"))
	tmpl.Execute(w, results)
}

func formatFloat(value float64, precision int) string {
	return strconv.FormatFloat(value, 'f', precision, 64)
}

func main() {
	http.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.Dir("static"))))

	http.HandleFunc("/", indexHandler)
	http.HandleFunc("/calculate", calculateHandler)

	fmt.Println("Сервер запущено на http://localhost:8080")
	fmt.Println("Натисніть Ctrl+C для зупинки")
	http.ListenAndServe(":8080", nil)
}
