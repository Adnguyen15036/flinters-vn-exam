package services

import (
	"bufio"
	"encoding/csv"
	"flinters-vn-exam/app/config"
	"fmt"
	"io"
	"os"
	"strconv"

	"flinters-vn-exam/app/models"
	"flinters-vn-exam/app/utils"
)

func GenerateAggregateData() error {
	fileLocation := config.GetConfig().Application.FileDataLocation

	// fetch data
	data, err := fetchDataByCampaignIDFromFile(fileLocation)
	if err != nil {
		fmt.Println("error fetching data from file:", err)
		return err
	}

	// calculating
	calculateResult, err := calculatePerformance(data)
	if err != nil {
		fmt.Println("error calculate performance:", err)
		return err
	}

	// get top 10
	top10CTR := utils.GetTopNHighestCTR(calculateResult, 10)
	if err := utils.ExportCSV("output/top10_ctr.csv", top10CTR); err != nil {
		fmt.Println("error exporting CSV:", err)
		return err
	}

	top10CPA := utils.GetTopNLowestCPA(calculateResult, 10)
	if err := utils.ExportCSV("output/top10_cpa.csv", top10CPA); err != nil {
		fmt.Println("error exporting CSV:", err)
		return err
	}

	return nil
}

func fetchDataByCampaignIDFromFile(fileLocation string) (map[string]*models.AdData, error) {
	defer utils.TrackTime("fetchDataByCampaignIDFromFile")()
	file, err := os.Open(fileLocation)
	if err != nil {
		panic(err)
	}
	defer file.Close()

	reader := csv.NewReader(bufio.NewReaderSize(file, 4*1024*1024))
	reader.ReuseRecord = true
	reader.FieldsPerRecord = 6

	// Skip header
	if _, err := reader.Read(); err != nil {
		panic(err)
	}

	agg := make(map[string]*models.AdData, 100_000)

	for {
		row, err := reader.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			continue // skip bad row
		}

		campaignID := row[0]

		impressions, _ := strconv.ParseInt(row[2], 10, 64)
		clicks, _ := strconv.ParseInt(row[3], 10, 64)
		spend, _ := strconv.ParseFloat(row[4], 64)
		conversions, _ := strconv.ParseInt(row[5], 10, 64)

		a, ok := agg[campaignID]
		if !ok {
			a = &models.AdData{}
			agg[campaignID] = a
		}

		a.Impressions += impressions
		a.Clicks += clicks
		a.Spend += spend
		a.Conversions += conversions
	}

	return agg, nil
}

func calculatePerformance(agg map[string]*models.AdData) ([]*models.AggregatedResult, error) {
	defer utils.TrackTime("calculatePerformance")()
	result := make([]*models.AggregatedResult, 0, len(agg))

	for campaignID, a := range agg {
		ctr := utils.CalcCTR(a.Clicks, a.Impressions)
		cpa := utils.CalcCPA(a.Spend, a.Conversions)

		result = append(result, &models.AggregatedResult{
			CampaignID:       campaignID,
			TotalImpressions: a.Impressions,
			TotalClicks:      a.Clicks,
			TotalSpend:       a.Spend,
			TotalConversions: a.Conversions,
			CTR:              ctr,
			CPA:              cpa,
		})
	}

	return result, nil
}
