package utils

import (
	"sort"

	"flinters-vn-exam/app/models"
)

func CalcCTR(clicks, impressions int64) float64 {
	if impressions == 0 {
		return 0
	}
	return float64(clicks) / float64(impressions)
}

func CalcCPA(spend float64, conversions int64) *float64 {
	if conversions == 0 {
		return nil
	}
	v := spend / float64(conversions)
	return &v
}

func GetTopNHighestCTR(data []*models.AggregatedResult, topN int) []*models.AggregatedResult {
	defer TrackTime("GetTopNHighestCTR")()
	sort.Slice(data, func(i, j int) bool {
		return data[i].CTR > data[j].CTR
	})

	if len(data) < topN {
		topN = len(data)
	}

	return data[:topN]
}

func GetTopNLowestCPA(data []*models.AggregatedResult, topN int) []*models.AggregatedResult {
	defer TrackTime("GetTopNLowestCPA")()
	sort.Slice(data, func(i, j int) bool {
		ci, cj := data[i].CPA, data[j].CPA

		if ci == nil && cj == nil {
			return false
		}

		if ci == nil {
			return false
		}

		if cj == nil {
			return true
		}

		return *ci < *cj
	})

	topCPA := make([]*models.AggregatedResult, 0, topN)
	for _, r := range data {
		if r.CPA == nil {
			continue
		}
		topCPA = append(topCPA, r)
		if len(topCPA) == topN {
			break
		}
	}

	return topCPA
}
