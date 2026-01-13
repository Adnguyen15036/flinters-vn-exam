package utils

import (
	"encoding/csv"
	"fmt"
	"os"
	"strconv"

	"flinters-vn-exam/app/models"
)

func ExportCSV(filename string, data []*models.AggregatedResult) error {
	defer TrackTime("ExportCSV")()
	f, err := os.Create(filename)
	if err != nil {
		return err
	}
	defer f.Close()

	w := csv.NewWriter(f)
	defer w.Flush()

	// header
	w.Write([]string{
		"campaign_id",
		"total_impressions",
		"total_clicks",
		"total_spend",
		"total_conversions",
		"CTR",
		"CPA",
	})

	for _, r := range data {
		cpa := ""
		if r.CPA != nil {
			cpa = fmt.Sprintf("%.4f", *r.CPA)
		}

		w.Write([]string{
			r.CampaignID,
			strconv.FormatInt(r.TotalImpressions, 10),
			strconv.FormatInt(r.TotalClicks, 10),
			fmt.Sprintf("%.2f", r.TotalSpend),
			strconv.FormatInt(r.TotalConversions, 10),
			fmt.Sprintf("%.4f", r.CTR),
			cpa, // empty = null
		})
	}

	return w.Error()
}
