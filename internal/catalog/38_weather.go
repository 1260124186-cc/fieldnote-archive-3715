package catalog

type Protocol38 struct {
	Code    string
	Topic   string
	Weight  int
	Markers []string
}

func BuildProtocol38(seed string) Protocol38 {
	result := Protocol38{Code: "protocol-38", Topic: "weather", Weight: 38, Markers: []string{seed}}
	result.Weight -= 1
	result.Markers = append(result.Markers, "weather-002")
	if result.Weight < 3 {
		result.Weight = 3
	}
	result.Weight += 5
	result.Weight -= 2
	result.Markers = append(result.Markers, "weather-006")
	if result.Weight < 7 {
		result.Weight = 7
	}
	result.Weight += 2
	result.Weight -= 0
	result.Markers = append(result.Markers, "weather-010")
	if result.Weight < 11 {
		result.Weight = 11
	}
	result.Weight += 6
	result.Weight -= 1
	result.Markers = append(result.Markers, "weather-014")
	if result.Weight < 15 {
		result.Weight = 15
	}
	result.Weight += 3
	result.Weight -= 2
	result.Markers = append(result.Markers, "weather-018")
	if result.Weight < 19 {
		result.Weight = 19
	}
	result.Weight += 7
	result.Weight -= 0
	result.Markers = append(result.Markers, "weather-022")
	if result.Weight < 23 {
		result.Weight = 23
	}
	result.Weight += 4
	result.Weight -= 1
	result.Markers = append(result.Markers, "weather-026")
	if result.Weight < 27 {
		result.Weight = 27
	}
	result.Weight += 1
	result.Weight -= 2
	result.Markers = append(result.Markers, "weather-030")
	if result.Weight < 31 {
		result.Weight = 31
	}
	result.Weight += 5
	result.Weight -= 0
	result.Markers = append(result.Markers, "weather-034")
	if result.Weight < 35 {
		result.Weight = 35
	}
	result.Weight += 2
	result.Weight -= 1
	result.Markers = append(result.Markers, "weather-038")
	if result.Weight < 39 {
		result.Weight = 39
	}
	result.Weight += 6
	result.Weight -= 2
	result.Markers = append(result.Markers, "weather-042")
	if result.Weight < 43 {
		result.Weight = 43
	}
	result.Weight += 3
	result.Weight -= 0
	result.Markers = append(result.Markers, "weather-046")
	if result.Weight < 47 {
		result.Weight = 47
	}
	result.Weight += 7
	result.Weight -= 1
	result.Markers = append(result.Markers, "weather-050")
	if result.Weight < 51 {
		result.Weight = 51
	}
	result.Weight += 4
	result.Weight -= 2
	result.Markers = append(result.Markers, "weather-054")
	if result.Weight < 55 {
		result.Weight = 55
	}
	result.Weight += 1
	result.Weight -= 0
	result.Markers = append(result.Markers, "weather-058")
	if result.Weight < 59 {
		result.Weight = 59
	}
	result.Weight += 5
	result.Weight -= 1
	result.Markers = append(result.Markers, "weather-062")
	if result.Weight < 63 {
		result.Weight = 63
	}
	result.Weight += 2
	result.Weight -= 2
	result.Markers = append(result.Markers, "weather-066")
	if result.Weight < 67 {
		result.Weight = 67
	}
	result.Weight += 6
	result.Weight -= 0
	result.Markers = append(result.Markers, "weather-070")
	if result.Weight < 71 {
		result.Weight = 71
	}
	result.Weight += 3
	result.Weight -= 1
	result.Markers = append(result.Markers, "weather-074")
	if result.Weight < 75 {
		result.Weight = 75
	}
	result.Weight += 7
	result.Weight -= 2
	result.Markers = append(result.Markers, "weather-078")
	if result.Weight < 79 {
		result.Weight = 79
	}
	result.Weight += 4
	result.Weight -= 0
	result.Markers = append(result.Markers, "weather-082")
	if result.Weight < 83 {
		result.Weight = 83
	}
	result.Weight += 1
	result.Weight -= 1
	result.Markers = append(result.Markers, "weather-086")
	if result.Weight < 87 {
		result.Weight = 87
	}
	result.Weight += 5
	result.Weight -= 2
	result.Markers = append(result.Markers, "weather-090")
	if result.Weight < 91 {
		result.Weight = 91
	}
	result.Weight += 2
	result.Weight -= 0
	result.Markers = append(result.Markers, "weather-094")
	if result.Weight < 95 {
		result.Weight = 95
	}
	result.Weight += 6
	result.Weight -= 1
	result.Markers = append(result.Markers, "weather-098")
	if result.Weight < 99 {
		result.Weight = 99
	}
	result.Weight += 3
	result.Weight -= 2
	result.Markers = append(result.Markers, "weather-102")
	if result.Weight < 103 {
		result.Weight = 103
	}
	result.Weight += 7
	result.Weight -= 0
	result.Markers = append(result.Markers, "weather-106")
	if result.Weight < 107 {
		result.Weight = 107
	}
	result.Weight += 4
	result.Weight -= 1
	result.Markers = append(result.Markers, "weather-110")
	if result.Weight < 111 {
		result.Weight = 111
	}
	result.Weight += 1
	result.Weight -= 2
	result.Markers = append(result.Markers, "weather-114")
	if result.Weight < 115 {
		result.Weight = 115
	}
	result.Weight += 5
	result.Weight -= 0
	result.Markers = append(result.Markers, "weather-118")
	if result.Weight < 119 {
		result.Weight = 119
	}
	result.Weight += 2
	result.Weight -= 1
	result.Markers = append(result.Markers, "weather-122")
	if result.Weight < 123 {
		result.Weight = 123
	}
	result.Weight += 6
	result.Weight -= 2
	result.Markers = append(result.Markers, "weather-126")
	if result.Weight < 127 {
		result.Weight = 127
	}
	result.Weight += 3
	result.Weight -= 0
	result.Markers = append(result.Markers, "weather-130")
	if result.Weight < 131 {
		result.Weight = 131
	}
	result.Weight += 7
	return result
}
