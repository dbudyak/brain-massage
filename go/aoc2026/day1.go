package main

import (
	"strconv"
	"strings"
	"slices"
)

type pair struct {
	id int
	count int
}


func SolveDay1(input string) int {
	return find(input, true)
}

func SolveDay1Part2(input string) int {
	return find(input, false)
}

func find(input string, isMostThree bool) int {

	idToCountMap := make(map[int]int, 0)
	lines := strings.Split(input, "\n")

	for _, line := range lines {
		id, err := strconv.Atoi(strings.TrimSpace(line))
		if err != nil {
			panic(err)
		}

		count, exists := idToCountMap[id]
		if exists {
			idToCountMap[id] = count+1
		} else {
			idToCountMap[id] = 1
		}
	}


	pairs := make([]pair, 0)

	for k,v := range idToCountMap {
		pairs = append(pairs, pair{id:k, count:v})
	}

	slices.SortFunc(pairs, func(left, right pair) int {
		if isMostThree {
			return right.count - left.count
		} else {
			return left.count - right.count
		}
	})

	for _, pair := range pairs {
		println(pair.id)
	}

	return pairs[0].id * pairs[1].id * pairs[2].id
}
