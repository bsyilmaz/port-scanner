package portrange

import (
	"fmt"
	"sort"
	"strconv"
	"strings"
)

const (
	minPort = 1
	maxPort = 65535
)

func Parse(expression string) ([]int, error) {
	if strings.TrimSpace(expression) == "" {
		return nil, fmt.Errorf("port ifadesi bos")
	}
	seen := make(map[int]struct{})
	for _, segment := range strings.Split(expression, ",") {
		segment = strings.TrimSpace(segment)
		if segment == "" {
			continue
		}
		ports, err := parseSegment(segment)
		if err != nil {
			return nil, err
		}
		for _, p := range ports {
			seen[p] = struct{}{}
		}
	}
	if len(seen) == 0 {
		return nil, fmt.Errorf("hicbir port secilmedi")
	}
	result := make([]int, 0, len(seen))
	for p := range seen {
		result = append(result, p)
	}
	sort.Ints(result)
	return result, nil
}

func parseSegment(segment string) ([]int, error) {
	if !strings.Contains(segment, "-") {
		port, err := parsePort(segment)
		if err != nil {
			return nil, err
		}
		return []int{port}, nil
	}
	parts := strings.SplitN(segment, "-", 2)
	start, err := parsePort(parts[0])
	if err != nil {
		return nil, err
	}
	end, err := parsePort(parts[1])
	if err != nil {
		return nil, err
	}
	if start > end {
		return nil, fmt.Errorf("aralik tersine: %s", segment)
	}
	ports := make([]int, 0, end-start+1)
	for p := start; p <= end; p++ {
		ports = append(ports, p)
	}
	return ports, nil
}

func parsePort(raw string) (int, error) {
	port, err := strconv.Atoi(strings.TrimSpace(raw))
	if err != nil {
		return 0, fmt.Errorf("port sayi degil: %q", raw)
	}
	if port < minPort || port > maxPort {
		return 0, fmt.Errorf("port araligi disinda (%d-%d): %d", minPort, maxPort, port)
	}
	return port, nil
}
