package cli

import (
	"fmt"
	"strings"

	"github.com/Izura21/redq/internal/reddit"
)

func parseSort(s string) (reddit.Sort, error) {
	switch reddit.Sort(strings.ToLower(strings.TrimSpace(s))) {
	case reddit.SortHot, "":
		return reddit.SortHot, nil
	case reddit.SortNew:
		return reddit.SortNew, nil
	case reddit.SortTop:
		return reddit.SortTop, nil
	case reddit.SortRising:
		return reddit.SortRising, nil
	default:
		return "", fmt.Errorf("invalid sort: %q (hot, new, top, rising)", s)
	}
}

func parseTime(s string) (reddit.TimeRange, error) {
	switch reddit.TimeRange(strings.ToLower(strings.TrimSpace(s))) {
	case "":
		return "", nil
	case reddit.TimeHour:
		return reddit.TimeHour, nil
	case reddit.TimeDay:
		return reddit.TimeDay, nil
	case reddit.TimeWeek:
		return reddit.TimeWeek, nil
	case reddit.TimeMonth:
		return reddit.TimeMonth, nil
	case reddit.TimeYear:
		return reddit.TimeYear, nil
	case reddit.TimeAll:
		return reddit.TimeAll, nil
	default:
		return "", fmt.Errorf("invalid time window: %q (hour, day, week, month, year, all)", s)
	}
}

func parseSearchSort(s string) (reddit.SearchSort, error) {
	switch reddit.SearchSort(strings.ToLower(strings.TrimSpace(s))) {
	case reddit.SearchRelevance, "":
		return reddit.SearchRelevance, nil
	case reddit.SearchHot:
		return reddit.SearchHot, nil
	case reddit.SearchTop:
		return reddit.SearchTop, nil
	case reddit.SearchNew:
		return reddit.SearchNew, nil
	case reddit.SearchComments:
		return reddit.SearchComments, nil
	default:
		return "", fmt.Errorf("invalid search sort: %q (relevance, hot, top, new, comments)", s)
	}
}

func parseUserType(s string) (reddit.UserContentType, error) {
	switch reddit.UserContentType(strings.ToLower(strings.TrimSpace(s))) {
	case reddit.UserPosts, "":
		return reddit.UserPosts, nil
	case reddit.UserComments:
		return reddit.UserComments, nil
	default:
		return "", fmt.Errorf("invalid type: %q (posts, comments)", s)
	}
}
