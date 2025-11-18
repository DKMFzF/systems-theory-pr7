package main

import (
	"fmt"
	"math"
)

func task1Ranking() {
	fmt.Println("TASK 1")

	expertRanks := [][]int{
		{1, 2, 3, 4},
		{2, 1, 3, 4},
		{1, 3, 2, 4},
		{1, 2, 4, 3},
	}

	technologies := []string{"Go", "Rust", "Java", "Python"}
	m := len(expertRanks)
	n := len(technologies)

	sumRanks := make([]int, n)
	for i := 0; i < m; i++ {
		for j := 0; j < n; j++ {
			sumRanks[j] += expertRanks[i][j]
		}
	}

	fmt.Println("Суммы рангов по технологиям:")
	for i, tech := range technologies {
		fmt.Printf("%s: %d\n", tech, sumRanks[i])
	}

	totalSum := 0
	for _, sum := range sumRanks {
		totalSum += sum
	}
	averageRank := float64(totalSum) / float64(n)
	fmt.Printf("\nСредняя сумма рангов: %.1f\n", averageRank)

	S := 0.0
	for _, sum := range sumRanks {
		deviation := float64(sum) - averageRank
		S += deviation * deviation
	}
	fmt.Printf("Показатель S: %.2f\n", S)

	W := (12 * S) / (float64(m*m) * (float64(n*n*n) - float64(n)))
	fmt.Printf("Коэффициент конкордации W: %.3f\n", W)

	bestIndex := 0
	for i := 1; i < n; i++ {
		if sumRanks[i] < sumRanks[bestIndex] {
			bestIndex = i
		}
	}

	fmt.Printf("\nРЕЗУЛЬТАТЫ:\n")
	fmt.Printf("Коэффициент согласованности: %.3f\n", W)
	if W > 0.7 {
		fmt.Println("Согласованность мнений экспертов: ВЫСОКАЯ")
	} else if W > 0.5 {
		fmt.Println("Согласованность мнений экспертов: СРЕДНЯЯ")
	} else {
		fmt.Println("Согласованность мнений экспертов: НИЗКАЯ")
	}
	fmt.Printf("Рекомендуемая технология: %s (сумма рангов: %d)\n",
		technologies[bestIndex], sumRanks[bestIndex])
	fmt.Println()
}

func task2PairwiseComparison() {
	fmt.Println("TASK 2")

	comparisonMatrix := [][]float64{
		{1, 3, 5, 7},
		{1.0 / 3, 1, 3, 5},
		{1.0 / 5, 1.0 / 3, 1, 3},
		{1.0 / 7, 1.0 / 5, 1.0 / 3, 1},
	}

	criteria := []string{"Безопасность", "Надежность", "Масштабируемость", "Стоимость"}
	n := len(criteria)

	weights := make([]float64, n)
	geometricMeans := make([]float64, n)

	for i := 0; i < n; i++ {
		product := 1.0
		for j := 0; j < n; j++ {
			product *= comparisonMatrix[i][j]
		}
		geometricMeans[i] = math.Pow(product, 1.0/float64(n))
	}

	sumGeometricMeans := 0.0
	for _, gm := range geometricMeans {
		sumGeometricMeans += gm
	}

	for i := 0; i < n; i++ {
		weights[i] = geometricMeans[i] / sumGeometricMeans
	}

	fmt.Println("Весовые коэффициенты:")
	for i, criterion := range criteria {
		fmt.Printf("%s: %.3f\n", criterion, weights[i])
	}

	AW := make([]float64, n)
	for i := 0; i < n; i++ {
		sum := 0.0
		for j := 0; j < n; j++ {
			sum += comparisonMatrix[i][j] * weights[j]
		}
		AW[i] = sum
	}

	lambdaMax := 0.0
	for i := 0; i < n; i++ {
		lambdaMax += AW[i] / weights[i]
	}
	lambdaMax /= float64(n)

	CI := (lambdaMax - float64(n)) / float64(n-1)

	randomIndex := map[int]float64{
		3: 0.58,
		4: 0.90,
		5: 1.12,
		6: 1.24,
	}
	CR := CI / randomIndex[n]

	bestCriterionIndex := 0
	for i := 1; i < n; i++ {
		if weights[i] > weights[bestCriterionIndex] {
			bestCriterionIndex = i
		}
	}

	fmt.Printf("\nПРОВЕРКА СОГЛАСОВАННОСТИ:\n")
	fmt.Printf("λ_max: %.3f\n", lambdaMax)
	fmt.Printf("Индекс согласованности (ИС): %.3f\n", CI)
	fmt.Printf("Отношение согласованности (ОС): %.3f\n", CR)

	if CR < 0.1 {
		fmt.Println("Мнение эксперта: СОГЛАСОВАНО ✓")
	} else {
		fmt.Println("Мнение эксперта: НЕСОГЛАСОВАНО ✗")
	}

	fmt.Printf("\nРЕЗУЛЬТАТЫ:\n")
	fmt.Printf("Наиболее важный критерий: %s (вес: %.3f)\n",
		criteria[bestCriterionIndex], weights[bestCriterionIndex])
	fmt.Println()
}

func task3QualityAssessment() {
	fmt.Println("TASK 3")

	type Criterion struct {
		Name   string
		Score  float64
		Weight float64
	}

	criteria := []Criterion{
		{"Функциональность", 9, 0.40},
		{"Надежность", 8, 0.30},
		{"Производительность", 7, 0.20},
		{"Удобство использования", 6, 0.10},
	}

	totalScore := 0.0
	weightedScores := make(map[string]float64)

	fmt.Println("Оценки по критериям:")
	for _, criterion := range criteria {
		weightedScore := criterion.Score * criterion.Weight
		weightedScores[criterion.Name] = weightedScore
		totalScore += weightedScore

		fmt.Printf("%s: %.1f/10 × %.2f = %.2f\n",
			criterion.Name, criterion.Score, criterion.Weight, weightedScore)
	}

	fmt.Printf("\nИНТЕГРАЛЬНАЯ ОЦЕНКА: %.1f/10\n", totalScore)

	var qualityLevel string
	var recommendation string

	switch {
	case totalScore >= 9:
		qualityLevel = "ОТЛИЧНОЕ"
		recommendation = "Модуль готов к промышленной эксплуатации"
	case totalScore >= 8:
		qualityLevel = "ОЧЕНЬ ХОРОШЕЕ"
		recommendation = "Рекомендуется к использованию, возможны незначительные улучшения"
	case totalScore >= 7:
		qualityLevel = "ХОРОШЕЕ"
		recommendation = "Требует доработки по отдельным критериям перед внедрением"
	case totalScore >= 6:
		qualityLevel = "УДОВЛЕТВОРИТЕЛЬНОЕ"
		recommendation = "Необходима серьезная доработка"
	default:
		qualityLevel = "НЕУДОВЛЕТВОРИТЕЛЬНОЕ"
		recommendation = "Требуется переработка модуля"
	}

	fmt.Printf("УРОВЕНЬ КАЧЕСТВА: %s\n", qualityLevel)

	fmt.Println("\nРЕКОМЕНДАЦИИ:")
	fmt.Println(recommendation)

	lowestScore := 10.0
	var worstCriterion string
	for _, criterion := range criteria {
		if criterion.Score < lowestScore {
			lowestScore = criterion.Score
			worstCriterion = criterion.Name
		}
	}

	fmt.Printf("Наименее развитый критерий: %s (%.1f/10)\n", worstCriterion, lowestScore)
	fmt.Println()
}

func main() {

	task1Ranking()
	task2PairwiseComparison()
	task3QualityAssessment()
}
