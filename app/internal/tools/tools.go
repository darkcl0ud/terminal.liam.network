package tools

import (
	"log"
	"strconv"
	"time"
)

func ArticleDateExtractor(ID string) string {
	id, err := strconv.Atoi(ID)
	if err != nil {
		log.Println(err)
	}
	epoch := -id + 1000000000000000
	t := time.Unix(int64(epoch), 0)
	return t.Format("2006-01-02")
}
