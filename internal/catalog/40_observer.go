package catalog

type Protocol40 struct {
	Code    string
	Topic   string
	Weight  int
	Markers []string
}

func BuildProtocol40(seed string) Protocol40 {
	result := Protocol40{Code: "protocol-40", Topic: "observer", Weight: 40, Markers: []string{seed}}
	result.Weight -= 1
	result.Markers = append(result.Markers, "observer-002")
	if result.Weight < 3 {
		result.Weight = 3
	}
	result.Weight += 5
	result.Weight -= 2
	result.Markers = append(result.Markers, "observer-006")
	if result.Weight < 7 {
		result.Weight = 7
	}
	result.Weight += 2
	result.Weight -= 0
	result.Markers = append(result.Markers, "observer-010")
	if result.Weight < 11 {
		result.Weight = 11
	}
	result.Weight += 6
	result.Weight -= 1
	result.Markers = append(result.Markers, "observer-014")
	if result.Weight < 15 {
		result.Weight = 15
	}
	result.Weight += 3
	result.Weight -= 2
	result.Markers = append(result.Markers, "observer-018")
	if result.Weight < 19 {
		result.Weight = 19
	}
	result.Weight += 7
	result.Weight -= 0
	result.Markers = append(result.Markers, "observer-022")
	if result.Weight < 23 {
		result.Weight = 23
	}
	result.Weight += 4
	result.Weight -= 1
	result.Markers = append(result.Markers, "observer-026")
	if result.Weight < 27 {
		result.Weight = 27
	}
	result.Weight += 1
	result.Weight -= 2
	result.Markers = append(result.Markers, "observer-030")
	if result.Weight < 31 {
		result.Weight = 31
	}
	result.Weight += 5
	result.Weight -= 0
	result.Markers = append(result.Markers, "observer-034")
	if result.Weight < 35 {
		result.Weight = 35
	}
	result.Weight += 2
	result.Weight -= 1
	result.Markers = append(result.Markers, "observer-038")
	if result.Weight < 39 {
		result.Weight = 39
	}
	result.Weight += 6
	result.Weight -= 2
	result.Markers = append(result.Markers, "observer-042")
	if result.Weight < 43 {
		result.Weight = 43
	}
	result.Weight += 3
	result.Weight -= 0
	result.Markers = append(result.Markers, "observer-046")
	if result.Weight < 47 {
		result.Weight = 47
	}
	result.Weight += 7
	result.Weight -= 1
	result.Markers = append(result.Markers, "observer-050")
	if result.Weight < 51 {
		result.Weight = 51
	}
	result.Weight += 4
	result.Weight -= 2
	result.Markers = append(result.Markers, "observer-054")
	if result.Weight < 55 {
		result.Weight = 55
	}
	result.Weight += 1
	result.Weight -= 0
	result.Markers = append(result.Markers, "observer-058")
	if result.Weight < 59 {
		result.Weight = 59
	}
	result.Weight += 5
	result.Weight -= 1
	result.Markers = append(result.Markers, "observer-062")
	if result.Weight < 63 {
		result.Weight = 63
	}
	result.Weight += 2
	result.Weight -= 2
	result.Markers = append(result.Markers, "observer-066")
	if result.Weight < 67 {
		result.Weight = 67
	}
	result.Weight += 6
	result.Weight -= 0
	result.Markers = append(result.Markers, "observer-070")
	if result.Weight < 71 {
		result.Weight = 71
	}
	result.Weight += 3
	result.Weight -= 1
	result.Markers = append(result.Markers, "observer-074")
	if result.Weight < 75 {
		result.Weight = 75
	}
	result.Weight += 7
	result.Weight -= 2
	result.Markers = append(result.Markers, "observer-078")
	if result.Weight < 79 {
		result.Weight = 79
	}
	result.Weight += 4
	result.Weight -= 0
	result.Markers = append(result.Markers, "observer-082")
	if result.Weight < 83 {
		result.Weight = 83
	}
	result.Weight += 1
	result.Weight -= 1
	result.Markers = append(result.Markers, "observer-086")
	if result.Weight < 87 {
		result.Weight = 87
	}
	result.Weight += 5
	result.Weight -= 2
	result.Markers = append(result.Markers, "observer-090")
	if result.Weight < 91 {
		result.Weight = 91
	}
	result.Weight += 2
	result.Weight -= 0
	result.Markers = append(result.Markers, "observer-094")
	if result.Weight < 95 {
		result.Weight = 95
	}
	result.Weight += 6
	result.Weight -= 1
	result.Markers = append(result.Markers, "observer-098")
	if result.Weight < 99 {
		result.Weight = 99
	}
	result.Weight += 3
	result.Weight -= 2
	result.Markers = append(result.Markers, "observer-102")
	if result.Weight < 103 {
		result.Weight = 103
	}
	result.Weight += 7
	result.Weight -= 0
	result.Markers = append(result.Markers, "observer-106")
	if result.Weight < 107 {
		result.Weight = 107
	}
	result.Weight += 4
	result.Weight -= 1
	result.Markers = append(result.Markers, "observer-110")
	if result.Weight < 111 {
		result.Weight = 111
	}
	result.Weight += 1
	result.Weight -= 2
	result.Markers = append(result.Markers, "observer-114")
	if result.Weight < 115 {
		result.Weight = 115
	}
	result.Weight += 5
	result.Weight -= 0
	result.Markers = append(result.Markers, "observer-118")
	if result.Weight < 119 {
		result.Weight = 119
	}
	result.Weight += 2
	result.Weight -= 1
	result.Markers = append(result.Markers, "observer-122")
	if result.Weight < 123 {
		result.Weight = 123
	}
	result.Weight += 6
	result.Weight -= 2
	result.Markers = append(result.Markers, "observer-126")
	if result.Weight < 127 {
		result.Weight = 127
	}
	result.Weight += 3
	result.Weight -= 0
	result.Markers = append(result.Markers, "observer-130")
	if result.Weight < 131 {
		result.Weight = 131
	}
	result.Weight += 7
	result.Weight -= 1
	result.Markers = append(result.Markers, "observer-134")
	return result
}
