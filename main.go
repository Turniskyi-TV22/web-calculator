package main

import (
	"encoding/json"
	"fmt"
	"math"
	"net/http"
	"strconv"
	"strings"
)

func parseJsonValue(data map[string]string, key string) float64 {
	strVal := data[key]
	strVal = strings.ReplaceAll(strVal, ",", ".")
	val, _ := strconv.ParseFloat(strVal, 64)
	return val
}

func calcLab1Task1(w http.ResponseWriter, r *http.Request) {
	if r.Method == "POST" {
		if err := r.ParseForm(); err != nil {
			fmt.Fprintf(w, "ParseForm() err: %v", err)
			return
		}

		var reqData map[string]string
		decoder := json.NewDecoder(r.Body)
		if err := decoder.Decode(&reqData); err != nil {
			fmt.Fprintf(w, "Помилка читання JSON: %v", err)
			return
		}
		defer r.Body.Close()

		Hp := parseJsonValue(reqData, "Hp")
		Cp := parseJsonValue(reqData, "Cp")
		Sp := parseJsonValue(reqData, "Sp")
		Np := parseJsonValue(reqData, "Np")
		Op := parseJsonValue(reqData, "Op")
		Wp := parseJsonValue(reqData, "Wp")
		Ap := parseJsonValue(reqData, "Ap")

		fmt.Printf("Отримані дані Завдання 1.1: Hp=%v, Cp=%v, Sp=%v, Np=%v, Op=%v, Wp=%v, Ap=%v\n", Hp, Cp, Sp, Np, Op, Wp, Ap)

		Kpc := 100 / (100 - Wp)
		Kpg := 100 / (100 - Wp - Ap)
		arrayC := [...]float64{Hp * Kpc, Cp * Kpc, Sp * Kpc, Np * Kpc, Op * Kpc, Ap * Kpc}
		arrayG := [...]float64{Hp * Kpg, Cp * Kpg, Sp * Kpg, Np * Kpg, Op * Kpg}
		Qpn := (339*Cp + 1030*Hp - 108.8*(Op-Sp) - 25*Wp) / 1000
		Qcn := (Qpn + 0.025*Wp) * 100 / (100 - Wp)
		Qgn := (Qpn + 0.025*Wp) * 100 / (100 - Wp - Ap)

		answer := "== РЕЗУЛЬТАТИ РОЗРАХУНКУ == \n" +
			"Коефіцієнт переходу до сухої маси (K<sup>PC</sup>): " + strconv.FormatFloat(Kpc, 'f', 2, 64) + "\n" +
			"Коефіцієнт переходу до горючої маси (K<sup>PГ</sup>): " + strconv.FormatFloat(Kpg, 'f', 2, 64) + "\n" +
			"Склад сухої маси: " + "H: " + strconv.FormatFloat(arrayC[0], 'f', 2, 64) +
			"%; C: " + strconv.FormatFloat(arrayC[1], 'f', 2, 64) +
			"%; S: " + strconv.FormatFloat(arrayC[2], 'f', 2, 64) +
			"%; N: " + strconv.FormatFloat(arrayC[3], 'f', 2, 64) +
			"%; O: " + strconv.FormatFloat(arrayC[4], 'f', 2, 64) +
			"%; A: " + strconv.FormatFloat(arrayC[5], 'f', 2, 64) + "%;\n" +
			"Склад горючої маси: " + "H: " + strconv.FormatFloat(arrayG[0], 'f', 2, 64) +
			"%; C: " + strconv.FormatFloat(arrayG[1], 'f', 2, 64) +
			"%; S: " + strconv.FormatFloat(arrayG[2], 'f', 2, 64) +
			"%; N: " + strconv.FormatFloat(arrayG[3], 'f', 2, 64) +
			"%; O: " + strconv.FormatFloat(arrayG[4], 'f', 2, 64) + "%;\n" +
			"Робоча маса (Q<sup>P</sup><sub>H</sub>), МДж/кг : " + strconv.FormatFloat(Qpn, 'f', 2, 64) + "\n" +
			"Суха маса (Q<sup>C</sup><sub>H</sub>), МДж/кг : " + strconv.FormatFloat(Qcn, 'f', 2, 64) + "\n" +
			"Горюча маса (Q<sup>Г</sup><sub>H</sub>), МДж/кг : " + strconv.FormatFloat(Qgn, 'f', 2, 64)

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]string{"answer": answer})

	}
}

func calcLab1Task2(w http.ResponseWriter, r *http.Request) {
	if r.Method == "POST" {
		if err := r.ParseForm(); err != nil {
			fmt.Fprintf(w, "ParseForm() err: %v", err)
			return
		}

		var reqData map[string]string
		decoder := json.NewDecoder(r.Body)
		if err := decoder.Decode(&reqData); err != nil {
			fmt.Fprintf(w, "Помилка читання JSON: %v", err)
			return
		}
		defer r.Body.Close()

		Cg := parseJsonValue(reqData, "Cg")
		Hg := parseJsonValue(reqData, "Hg")
		Og := parseJsonValue(reqData, "Og")
		Sg := parseJsonValue(reqData, "Sg")
		Qdaf := parseJsonValue(reqData, "Qdaf")
		Wp := parseJsonValue(reqData, "Wp")
		Ac := parseJsonValue(reqData, "Ac")
		Vg := parseJsonValue(reqData, "Vg")

		fmt.Printf("Отримані дані Завдання 2: Cg=%v, Hg=%v, Og=%v, Sg=%v, Qdaf=%v, Wp=%v, Ac=%v, Vg=%v\n", Cg, Hg, Og, Sg, Qdaf, Wp, Ac, Vg)

		Cp := Cg * (100 - Wp - Ac) / 100
		Hp := Hg * (100 - Wp - Ac) / 100
		Op := Og * (100 - Wp - Ac) / 100
		Sp := Sg * (100 - Wp - Ac) / 100
		Vp := Vg * (100 - Wp) / 100
		Ap := Ac * (100 - Wp) / 100

		Qr := Qdaf*(100-Wp-Ap)/100 - 0.025*Wp

		answer := "== РЕЗУЛЬТАТИ РОЗРАХУНКУ == \n" +
			"Склад робочої маси мазуту: " + "H: " + strconv.FormatFloat(Hp, 'f', 2, 64) +
			"%; C: " + strconv.FormatFloat(Cp, 'f', 2, 64) +
			"%; S: " + strconv.FormatFloat(Sp, 'f', 2, 64) +
			"%; O: " + strconv.FormatFloat(Op, 'f', 2, 64) +
			"%; A: " + strconv.FormatFloat(Ap, 'f', 2, 64) +
			"%; V: " + strconv.FormatFloat(Vp, 'f', 2, 64) + "%;\n" +
			"Нижча теплота згоряння (Q<sup>r</sup><sub>i</sub>), МДж/кг : " + strconv.FormatFloat(Qr, 'f', 2, 64)

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]string{"answer": answer})

	}
}

func calcLab2Task1(w http.ResponseWriter, r *http.Request) {
	if r.Method == "POST" {
		var reqData map[string]string
		decoder := json.NewDecoder(r.Body)
		if err := decoder.Decode(&reqData); err != nil {
			fmt.Fprintf(w, "Помилка читання JSON: %v", err)
			return
		}
		defer r.Body.Close()

		B_coal := parseJsonValue(reqData, "B_coal")
		Q_coal := parseJsonValue(reqData, "Q_coal")
		awin_coal := parseJsonValue(reqData, "awin_coal")
		A_coal := parseJsonValue(reqData, "A_coal")
		Gwin_coal := parseJsonValue(reqData, "Gwin_coal")
		n_coal := parseJsonValue(reqData, "n_coal")

		B_mazut := parseJsonValue(reqData, "B_mazut")
		Q_mazut := parseJsonValue(reqData, "Q_mazut")
		awin_mazut := parseJsonValue(reqData, "awin_mazut")
		A_mazut := parseJsonValue(reqData, "A_mazut")
		n_mazut := parseJsonValue(reqData, "n_mazut")

		var K_coal, E_coal float64
		if Q_coal > 0 {
			K_coal = (1e6 / Q_coal) * awin_coal * (A_coal / (100 - Gwin_coal)) * (1 - n_coal)
			E_coal = 1e-6 * K_coal * Q_coal * B_coal
		}

		var K_mazut, E_mazut float64
		if Q_mazut > 0 {
			K_mazut = (1e6 / Q_mazut) * awin_mazut * (A_mazut / 100) * (1 - n_mazut)
			E_mazut = 1e-6 * K_mazut * Q_mazut * B_mazut
		}

		K_gas := 0.0
		E_gas := 0.0

		answer := fmt.Sprintf(`== РЕЗУЛЬТАТИ РОЗРАХУНКУ ==
								<br><b>Вугілля:</b>
								Показник емісії твердих частинок (k<sub>тв</sub>): %.2f г/ГДж
								Валовий викид (E<sub>тв</sub>): %.2f т

								<br><b>Мазут:</b>
								Показник емісії твердих частинок (k<sub>тв</sub>): %.2f г/ГДж
								Валовий викид (E<sub>тв</sub>): %.2f т

								<br><b>Природний газ:</b>
								Показник емісії твердих частинок (k<sub>тв</sub>): %.2f г/ГДж
								Валовий викид (E<sub>тв</sub>): %.2f т`,
			K_coal, E_coal,
			K_mazut, E_mazut,
			K_gas, E_gas)

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]string{"answer": answer})
	}
}

func calcLab3Task1(w http.ResponseWriter, r *http.Request) {
	if r.Method == "POST" {
		var reqData map[string]string
		decoder := json.NewDecoder(r.Body)
		if err := decoder.Decode(&reqData); err != nil {
			fmt.Fprintf(w, "Помилка читання JSON: %v", err)
			return
		}
		defer r.Body.Close()

		P_c := parseJsonValue(reqData, "P")
		sigma1 := parseJsonValue(reqData, "sigma1")
		sigma2 := parseJsonValue(reqData, "sigma2")
		B := parseJsonValue(reqData, "B")
		tolerance := 0.05

		deltaW1 := math.Erf((P_c * tolerance) / (sigma1 * math.Sqrt2))

		W1 := P_c * 24 * deltaW1
		W2 := P_c * 24 * (1 - deltaW1)
		Pr1 := W1 * B
		Sh1 := W2 * B
		Net1 := Pr1 - Sh1

		deltaW2 := math.Erf((P_c * tolerance) / (sigma2 * math.Sqrt2))

		W3 := P_c * 24 * deltaW2
		W4 := P_c * 24 * (1 - deltaW2)
		Pr2 := W3 * B
		Sh2 := W4 * B
		Net2 := Pr2 - Sh2

		answer := fmt.Sprintf(`== РЕЗУЛЬТАТИ РОЗРАХУНКУ ==
					<br<b>До вдосконалення (σ<sub>1</sub> = %.2f):</b>
					Частка енергії без штрафу: %.1f%%
					Енергія без штрафу (W<sub>1</sub>): %.2f МВт·год
					Енергія зі штрафом (W<sub>2</sub>): %.2f МВт·год
					Прибуток (П<sub>1</sub>): %.1f тис. грн
					Штраф (Ш<sub>1</sub>): %.1f тис. грн
					Чистий результат: <b>%.1f тис. грн</b>

					<br><b>Після вдосконалення (σ<sub>2</sub> = %.2f):</b>
					Частка енергії без штрафу: %.1f%%
					Енергія без штрафу (W<sub>3</sub>): %.2f МВт·год
					Енергія зі штрафом (W<sub>4</sub>): %.2f МВт·год
					Прибуток (П<sub>2</sub>): %.1f тис. грн
					Штраф (Ш<sub>2</sub>): %.1f тис. грн
					Чистий результат: <b>%.1f тис. грн</b>`,
			sigma1, deltaW1*100, W1, W2, Pr1, Sh1, Net1,
			sigma2, deltaW2*100, W3, W4, Pr2, Sh2, Net2)

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]string{"answer": answer})
	}
}

func calcLab4Task1(w http.ResponseWriter, r *http.Request) {
	if r.Method == "POST" {
		var reqData map[string]string
		decoder := json.NewDecoder(r.Body)
		if err := decoder.Decode(&reqData); err != nil {
			fmt.Fprintf(w, "Помилка читання JSON: %v", err)
			return
		}
		defer r.Body.Close()

		Ik := parseJsonValue(reqData, "Ik")
		tf := parseJsonValue(reqData, "tf")
		Sm := parseJsonValue(reqData, "Sm")
		Unom := parseJsonValue(reqData, "Unom")
		jek := parseJsonValue(reqData, "jek")
		Ct := parseJsonValue(reqData, "Ct")

		fmt.Printf("Отримані дані Завдання 4.1: Ik=%v, tf=%v, Sm=%v, Unom=%v, jek=%v, Ct=%v\n", Ik, tf, Sm, Unom, jek, Ct)

		if Unom == 0 || jek == 0 || Ct == 0 {
			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(map[string]string{"answer": "Помилка: U<sub>ном</sub>, j<sub>ek</sub> та C<sub>T</sub> не можуть дорівнювати нулю."})
			return
		}

		Im := (Sm / 2) / (math.Sqrt(3) * Unom)
		Im_pa := 2 * Im
		sek := Im / jek
		smin := (Ik * 1000 * math.Sqrt(tf)) / Ct

		answer := fmt.Sprintf(`== РЕЗУЛЬТАТИ РОЗРАХУНКУ ==
							<br>
							<br>Розрахунковий струм для нормального режиму (I<sub>m</sub>): <b>%.2f А</b>
							<br>Розрахунковий струм для післяаварійного режиму (I<sub>m,па</sub>): <b>%.2f А</b>
							<br>Економічний переріз (s<sub>ек</sub>): <b>%.2f мм²</b>
							<br>Мінімальний переріз за термічною стійкістю (s<sub>min</sub>): <b>%.2f мм²</b>`,
			Im, Im_pa, sek, smin)

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]string{"answer": answer})
	}
}

func calcLab4Task2(w http.ResponseWriter, r *http.Request) {
	if r.Method == "POST" {
		var reqData map[string]string
		decoder := json.NewDecoder(r.Body)
		if err := decoder.Decode(&reqData); err != nil {
			fmt.Fprintf(w, "Помилка читання JSON: %v", err)
			return
		}
		defer r.Body.Close()

		Sk := parseJsonValue(reqData, "Sk")
		Ucn := parseJsonValue(reqData, "Ucn")
		Uk := parseJsonValue(reqData, "Uk")
		Snom := parseJsonValue(reqData, "Snom")

		if Sk == 0 || Snom == 0 {
			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(map[string]string{"answer": "Помилка: Потужність системи (S<sub>k</sub>) та трансформатора (S<sub>ном.т</sub>) не можуть дорівнювати нулю."})
			return
		}

		Xc := (Ucn * Ucn) / Sk
		Xt := (Uk / 100) * ((Ucn * Ucn) / Snom)
		Xsum := Xc + Xt
		var Ip0 float64
		if Xsum > 0 {
			Ip0 = Ucn / (math.Sqrt(3) * Xsum)
		}

		answer := fmt.Sprintf(`== РЕЗУЛЬТАТИ РОЗРАХУНКУ ==
			<br>
			<br>Опір системи (X<sub>C</sub>): <b>%.2f Ом</b>
			<br>Опір трансформатора (X<sub>T</sub>): <b>%.2f Ом</b>
			<br>Сумарний опір (X<sub>&Sigma;</sub>): <b>%.2f Ом</b>
			<br>Початкове діюче значення струму трифазного КЗ (I<sub>п0</sub>): <b>%.2f кА</b>`,
			Xc, Xt, Xsum, Ip0)

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]string{"answer": answer})
	}
}

func calcLab4Task3(w http.ResponseWriter, r *http.Request) {
	if r.Method == "POST" {
		var reqData map[string]string
		decoder := json.NewDecoder(r.Body)
		if err := decoder.Decode(&reqData); err != nil {
			fmt.Fprintf(w, "Помилка читання JSON: %v", err)
			return
		}
		defer r.Body.Close()

		Uvn := parseJsonValue(reqData, "Uvn")
		Unn := parseJsonValue(reqData, "Unn")
		Ukmax := parseJsonValue(reqData, "Ukmax")
		Snom := parseJsonValue(reqData, "Snom")

		if Snom == 0 || Uvn == 0 {
			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(map[string]string{"answer": "Помилка: S<sub>ном.т</sub> та U<sub>в.н</sub> не можуть дорівнювати нулю."})
			return
		}

		Rc_n := 10.65
		Xc_n := 24.02
		Rc_min := 34.88
		Xc_min := 65.68

		Xt := (Ukmax * math.Pow(Uvn, 2)) / (100 * Snom)
		Xsh_n := Xc_n + Xt
		Xsh_min := Xc_min + Xt
		Kpr := math.Pow(Unn, 2) / math.Pow(Uvn, 2)

		Rsh_n_real := Rc_n * Kpr
		Xsh_n_real := Xsh_n * Kpr
		Zsh_n_real := math.Sqrt(math.Pow(Rsh_n_real, 2) + math.Pow(Xsh_n_real, 2))

		Rsh_min_real := Rc_min * Kpr
		Xsh_min_real := Xsh_min * Kpr
		Zsh_min_real := math.Sqrt(math.Pow(Rsh_min_real, 2) + math.Pow(Xsh_min_real, 2))

		I3_n := (Unn * 1000) / (math.Sqrt(3) * Zsh_n_real)
		I2_n := I3_n * (math.Sqrt(3) / 2)

		I3_min := (Unn * 1000) / (math.Sqrt(3) * Zsh_min_real)
		I2_min := I3_min * (math.Sqrt(3) / 2)

		answer := fmt.Sprintf(`== РЕЗУЛЬТАТИ РОЗРАХУНКУ ==
							<br>
							<br>Опір трансформатора (X<sub>T</sub>): <b>%.2f Ом</b>
							<br>Коефіцієнт приведення (k<sub>пр</sub>): <b>%.4f</b>
							<br>
							<br><b>Нормальний режим:</b>
							<br>Дійсний опір (Z<sub>ш.н</sub>): <b>%.2f Ом</b>
							<br>Струм трифазного КЗ (I<sup>(3)</sup><sub>ш.н</sub>): <b>%.0f А</b>
							<br>Струм двофазного КЗ (I<sup>(2)</sup><sub>ш.н</sub>): <b>%.0f А</b>
							<br>
							<br><b>Мінімальний режим:</b>
							<br>Дійсний опір (Z<sub>ш.min</sub>): <b>%.2f Ом</b>
							<br>Струм трифазного КЗ (I<sup>(3)</sup><sub>ш.min</sub>): <b>%.0f А</b>
							<br>Струм двофазного КЗ (I<sup>(2)</sup><sub>ш.min</sub>): <b>%.0f А</b>`,
			Xt, Kpr,
			Zsh_n_real, I3_n, I2_n,
			Zsh_min_real, I3_min, I2_min)

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]string{"answer": answer})
	}
}

func calcLab5Task1(w http.ResponseWriter, r *http.Request) {
	if r.Method == "POST" {
		var reqData map[string]string
		decoder := json.NewDecoder(r.Body)
		if err := decoder.Decode(&reqData); err != nil {
			fmt.Fprintf(w, "Помилка читання JSON: %v", err)
			return
		}
		defer r.Body.Close()

		lineType := parseJsonValue(reqData, "lineType")
		L := parseJsonValue(reqData, "L")
		trType := parseJsonValue(reqData, "trType")
		swInType := parseJsonValue(reqData, "swInType")
		swSecType := parseJsonValue(reqData, "swSecType")
		N := parseJsonValue(reqData, "N")

		var w_line, t_line float64
		switch lineType {
		case 1:
			w_line, t_line = 0.007, 10
		case 2:
			w_line, t_line = 0.02, 8
		case 3:
			w_line, t_line = 0.02, 10
		case 4:
			w_line, t_line = 0.03, 44
		case 5:
			w_line, t_line = 0.005, 17.5
		}

		var w_tr, t_tr, tp_tr float64
		switch trType {
		case 1:
			w_tr, t_tr, tp_tr = 0.015, 100, 43
		case 2:
			w_tr, t_tr, tp_tr = 0.02, 80, 28
		case 3:
			w_tr, t_tr, tp_tr = 0.005, 60, 10
		case 4:
			w_tr, t_tr, tp_tr = 0.05, 60, 10
		}

		var w_sw_in, t_sw_in float64
		switch swInType {
		case 1:
			w_sw_in, t_sw_in = 0.01, 30
		case 2:
			w_sw_in, t_sw_in = 0.02, 15
		case 3:
			w_sw_in, t_sw_in = 0.01, 15
		}

		var w_sw_sec float64
		switch swSecType {
		case 1:
			w_sw_sec = 0.01
		case 2:
			w_sw_sec = 0.02
		case 3:
			w_sw_sec = 0.01
		}

		w_bus, t_bus := 0.03, 2.0

		w_oc := (w_line * L) + w_tr + w_sw_in + (w_bus * N)
		var t_v_oc float64
		if w_oc > 0 {
			t_v_oc = ((w_line * L * t_line) + (w_tr * t_tr) + (w_sw_in * t_sw_in) + (w_bus * N * t_bus)) / w_oc
		}

		k_a_oc := (w_oc * t_v_oc) / 8760
		k_p_oc := 1.2 * tp_tr / 8760
		w_dk := 2 * w_oc * (k_a_oc + k_p_oc)
		w_ds := w_dk + w_sw_sec

		answer := fmt.Sprintf(`== РЕЗУЛЬТАТИ РОЗРАХУНКУ ==
							<br>
							<br><b>Одноколова система:</b>
							<br>Частота відмов (&omega;<sub>ос</sub>): <b>%.4f рік<sup>-1</sup></b>
							<br>Середня тривалість відновлення (t<sub>в.ос</sub>): <b>%.2f год</b>
							<br>Коефіцієнт аварійного простою (k<sub>а.ос</sub>): <b>%.6f</b>
							<br>Коефіцієнт планового простою (k<sub>п.ос</sub>): <b>%.6f</b>
							<br>
							<br><b>Двоколова система:</b>
							<br>Частота відмов одночасно двох кіл (&omega;<sub>дк</sub>): <b>%.6f рік<sup>-1</sup></b>
							<br>Частота відмов двоколової системи з секційним вимикачем (&omega;<sub>дс</sub>): <b>%.4f рік<sup>-1</sup></b>`,
			w_oc, t_v_oc, k_a_oc, k_p_oc, w_dk, w_ds)

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]string{"answer": answer})
	}
}

func calcLab5Task2(w http.ResponseWriter, r *http.Request) {
	if r.Method == "POST" {
		var reqData map[string]string
		decoder := json.NewDecoder(r.Body)
		if err := decoder.Decode(&reqData); err != nil {
			fmt.Fprintf(w, "Помилка читання JSON: %v", err)
			return
		}
		defer r.Body.Close()

		Zpera := parseJsonValue(reqData, "Zpera")
		Zperp := parseJsonValue(reqData, "Zperp")
		omega := parseJsonValue(reqData, "w")
		tv := parseJsonValue(reqData, "tv")
		kp := parseJsonValue(reqData, "kp")
		Pm := parseJsonValue(reqData, "Pm")
		Tm := parseJsonValue(reqData, "Tm")

		MW_ned_a := omega * tv * Pm * Tm
		MW_ned_p := kp * Pm * Tm
		M_Zper := (Zpera * MW_ned_a) + (Zperp * MW_ned_p)

		answer := fmt.Sprintf(`== РЕЗУЛЬТАТИ РОЗРАХУНКУ ==
							<br>
							<br>Математичне сподівання аварійного недовідпущення електроенергії (M(W<sub>нед.а</sub>)): <b>%.2f кВт&middot;год</b>
							<br>Математичне сподівання планового недовідпущення електроенергії (M(W<sub>нед.п</sub>)): <b>%.2f кВт&middot;год</b>
							<br>Математичне сподівання збитків від переривання електропостачання (M(З<sub>пер</sub>)): <b>%.2f грн</b>`,
			MW_ned_a, MW_ned_p, M_Zper)

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]string{"answer": answer})
	}
}

func calcLab6Task1(w http.ResponseWriter, r *http.Request) {
	if r.Method == "POST" {
		var reqData map[string]string
		decoder := json.NewDecoder(r.Body)
		if err := decoder.Decode(&reqData); err != nil {
			fmt.Fprintf(w, "Помилка читання JSON: %v", err)
			return
		}
		defer r.Body.Close()

		Pn_shlif := parseJsonValue(reqData, "Pn")
		Kb_polir := parseJsonValue(reqData, "Kb")
		tg_cyrk := parseJsonValue(reqData, "tg")

		if Pn_shlif == 0 {
			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(map[string]string{"answer": "Помилка: Некоректні вхідні дані."})
			return
		}

		type EP struct {
			n  float64
			Pn float64
			Kv float64
			tg float64
		}

		shr1 := []EP{
			{4, Pn_shlif, 0.15, 1.33},
			{2, 14, 0.12, 1.0},
			{4, 42, 0.15, 1.33},
			{1, 36, 0.3, tg_cyrk},
			{1, 20, 0.5, 0.75},
			{1, 40, Kb_polir, 1.0},
			{2, 32, 0.2, 1.0},
			{1, 20, 0.65, 0.75},
		}
		tp_large := []EP{
			{2, 100, 0.2, 3.0},
			{2, 120, 0.8, 0.0},
		}

		var sum_nPn, sum_nPnKv, sum_nPnKvtg, sum_nPn2 float64
		for _, ep := range shr1 {
			sum_nPn += ep.n * ep.Pn
			sum_nPnKv += ep.n * ep.Pn * ep.Kv
			sum_nPnKvtg += ep.n * ep.Pn * ep.Kv * ep.tg
			sum_nPn2 += ep.n * math.Pow(ep.Pn, 2)
		}

		Kv_shr1 := sum_nPnKv / sum_nPn
		ne_shr1 := math.Pow(sum_nPn, 2) / sum_nPn2
		Kp_shr1 := 1.25

		Pp_shr1 := Kp_shr1 * sum_nPnKv
		Qp_shr1 := sum_nPnKvtg
		Sp_shr1 := math.Sqrt(math.Pow(Pp_shr1, 2) + math.Pow(Qp_shr1, 2))
		Ip_shr1 := Pp_shr1 / 0.38

		sum_nPn_shop := sum_nPn * 3
		sum_nPnKv_shop := sum_nPnKv * 3
		sum_nPnKvtg_shop := sum_nPnKvtg * 3
		sum_nPn2_shop := sum_nPn2 * 3

		for _, ep := range tp_large {
			sum_nPn_shop += ep.n * ep.Pn
			sum_nPnKv_shop += ep.n * ep.Pn * ep.Kv
			sum_nPnKvtg_shop += ep.n * ep.Pn * ep.Kv * ep.tg
			sum_nPn2_shop += ep.n * math.Pow(ep.Pn, 2)
		}

		Kv_shop := sum_nPnKv_shop / sum_nPn_shop
		ne_shop := math.Pow(sum_nPn_shop, 2) / sum_nPn2_shop
		Kp_shop := 0.7

		Pp_shop := Kp_shop * sum_nPnKv_shop
		Qp_shop := Kp_shop * sum_nPnKvtg_shop
		Sp_shop := math.Sqrt(math.Pow(Pp_shop, 2) + math.Pow(Qp_shop, 2))
		Ip_shop := Pp_shop / 0.38

		answer := fmt.Sprintf(`== РЕЗУЛЬТАТИ РОЗРАХУНКУ ==
							<br>
							<br><b>1. Розрахунок для розподільчої шини (ШР1, ШР2, ШР3):</b>
							<br>Груповий коефіцієнт використання (K<sub>в</sub>): <b>%.4f</b>
							<br>Ефективна кількість ЕП (n<sub>e</sub>): <b>%.0f</b>
							<br>Розрахунковий коефіцієнт активної потужності (K<sub>p</sub>): <b>%.2f</b>
							<br>Розрахункове активне навантаження (P<sub>p</sub>): <b>%.2f кВт</b>
							<br>Розрахункове реактивне навантаження (Q<sub>p</sub>): <b>%.2f квар</b>
							<br>Повна потужність (S<sub>p</sub>): <b>%.2f кВ&middot;А</b>
							<br>Розрахунковий груповий струм (I<sub>p</sub>): <b>%.2f А</b>
							<br>
							<br><b>2. Розрахунок для цеху в цілому (на шинах 0.38 кВ ТП):</b>
							<br>Груповий коефіцієнт використання (K<sub>в</sub>): <b>%.4f</b>
							<br>Ефективна кількість ЕП (n<sub>e</sub>): <b>%.0f</b>
							<br>Розрахунковий коефіцієнт активної потужності (K<sub>p</sub>): <b>%.2f</b>
							<br>Розрахункове активне навантаження (P<sub>p</sub>): <b>%.2f кВт</b>
							<br>Розрахункове реактивне навантаження (Q<sub>p</sub>): <b>%.2f квар</b>
							<br>Повна потужність (S<sub>p</sub>): <b>%.2f кВ&middot;А</b>
							<br>Розрахунковий груповий струм (I<sub>p</sub>): <b>%.2f А</b>`,
			Kv_shr1, ne_shr1, Kp_shr1, Pp_shr1, Qp_shr1, Sp_shr1, Ip_shr1,
			Kv_shop, ne_shop, Kp_shop, Pp_shop, Qp_shop, Sp_shop, Ip_shop)

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]string{"answer": answer})
	}
}

func main() {
	fs := http.FileServer(http.Dir("static"))
	http.Handle("/static/", http.StripPrefix("/static/", fs))

	//lab1
	http.HandleFunc("POST /api/calc/lab/1/task/1", calcLab1Task1)
	http.HandleFunc("POST /api/calc/lab/1/task/2", calcLab1Task2)

	http.HandleFunc("GET /lab/1/task/1", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, "pages/lab1/task1.html")
	})
	http.HandleFunc("GET /lab/1/task/2", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, "pages/lab1/task2.html")
	})

	//lab2
	http.HandleFunc("POST /api/calc/lab/2/task/1", calcLab2Task1)

	http.HandleFunc("GET /lab/2/task/1", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, "pages/lab2/task1.html")
	})

	//lab3
	http.HandleFunc("POST /api/calc/lab/3/task/1", calcLab3Task1)

	http.HandleFunc("GET /lab/3/task/1", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, "pages/lab3/task1.html")
	})

	//lab4
	http.HandleFunc("POST /api/calc/lab/4/task/1", calcLab4Task1)
	http.HandleFunc("POST /api/calc/lab/4/task/2", calcLab4Task2)
	http.HandleFunc("POST /api/calc/lab/4/task/3", calcLab4Task3)

	http.HandleFunc("GET /lab/4/task/1", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, "pages/lab4/task1.html")
	})
	http.HandleFunc("GET /lab/4/task/2", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, "pages/lab4/task2.html")
	})
	http.HandleFunc("GET /lab/4/task/3", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, "pages/lab4/task3.html")
	})

	//lab5
	http.HandleFunc("POST /api/calc/lab/5/task/1", calcLab5Task1)
	http.HandleFunc("POST /api/calc/lab/5/task/2", calcLab5Task2)

	http.HandleFunc("GET /lab/5/task/1", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, "pages/lab5/task1.html")
	})
	http.HandleFunc("GET /lab/5/task/2", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, "pages/lab5/task2.html")
	})

	//lab6
	http.HandleFunc("POST /api/calc/lab/6/task/1", calcLab6Task1)

	http.HandleFunc("GET /lab/6/task/1", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, "pages/lab6/task1.html")
	})

	fmt.Println("The server is running. Open it in your browser: http://localhost:8080")

	err := http.ListenAndServe(":8080", nil)
	if err != nil {
		fmt.Println("Server startup error:", err)
	}
}
