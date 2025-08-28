package main

import (
	"fmt"
	"time"
)

type result map[string]int

func countRegion(name string, delay time.Duration, ar, nk, ms, sh int, ch chan<- result) {
	fmt.Printf("Идет подсчет голосов в %s...\n", name)
	time.Sleep(delay)
	fmt.Printf("Подсчет голосов в %s завершен\n", name)

	ch <- result{
		"Арафат":  ar,
		"Николай": nk,
		"Муслим":  ms,
		"Шамиль":  sh,
	}
}

func main() {

	regions := []struct {
		name       string
		delay      time.Duration
		a, n, m, s int
	}{
		{"Алматинской области", 2 * time.Second, 220, 120, 80, 60},
		{"Жамбылской области", 1 * time.Second, 190, 110, 70, 50},
		{"Акмолинской области", 3 * time.Second, 150, 80, 90, 70},
	}

	ch := make(chan result, len(regions))

	for _, r := range regions {
		r := r
		go countRegion(r.name, r.delay, r.a, r.n, r.m, r.s, ch)
	}

	totals := map[string]int{"Арафат": 0, "Николай": 0, "Муслим": 0, "Шамиль": 0}
	for i := 0; i < len(regions); i++ {
		res := <-ch
		for k, v := range res {
			totals[k] += v
		}
	}

	fmt.Printf("Кандидат [%s] набрал [%d] голосов\n", "Арафат", totals["Арафат"])
	fmt.Printf("Кандидат [%s] набрал [%d] голосов\n", "Николай", totals["Николай"])
	fmt.Printf("Кандидат [%s] набрал [%d] голосов\n", "Муслим", totals["Муслим"])
	fmt.Printf("Кандидат [%s] набрал [%d] голосов\n", "Шамиль", totals["Шамиль"])
}
