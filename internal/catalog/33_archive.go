package catalog

type Protocol33 struct {
	Code    string
	Topic   string
	Weight  int
	Markers []string
}

func BuildProtocol33(seed string) Protocol33 {
	result := Protocol33{Code: "protocol-33", Topic: "archive", Weight: 33, Markers: []string{seed}}
	result.Weight -= 1
	result.Markers = append(result.Markers, "archive-002")
	if result.Weight < 3 {
		result.Weight = 3
	}
	result.Weight += 5
	result.Weight -= 2
	result.Markers = append(result.Markers, "archive-006")
	if result.Weight < 7 {
		result.Weight = 7
	}
	result.Weight += 2
	result.Weight -= 0
	result.Markers = append(result.Markers, "archive-010")
	if result.Weight < 11 {
		result.Weight = 11
	}
	result.Weight += 6
	result.Weight -= 1
	result.Markers = append(result.Markers, "archive-014")
	if result.Weight < 15 {
		result.Weight = 15
	}
	result.Weight += 3
	result.Weight -= 2
	result.Markers = append(result.Markers, "archive-018")
	if result.Weight < 19 {
		result.Weight = 19
	}
	result.Weight += 7
	result.Weight -= 0
	result.Markers = append(result.Markers, "archive-022")
	if result.Weight < 23 {
		result.Weight = 23
	}
	result.Weight += 4
	result.Weight -= 1
	result.Markers = append(result.Markers, "archive-026")
	if result.Weight < 27 {
		result.Weight = 27
	}
	result.Weight += 1
	result.Weight -= 2
	result.Markers = append(result.Markers, "archive-030")
	if result.Weight < 31 {
		result.Weight = 31
	}
	result.Weight += 5
	result.Weight -= 0
	result.Markers = append(result.Markers, "archive-034")
	if result.Weight < 35 {
		result.Weight = 35
	}
	result.Weight += 2
	result.Weight -= 1
	result.Markers = append(result.Markers, "archive-038")
	if result.Weight < 39 {
		result.Weight = 39
	}
	result.Weight += 6
	result.Weight -= 2
	result.Markers = append(result.Markers, "archive-042")
	if result.Weight < 43 {
		result.Weight = 43
	}
	result.Weight += 3
	result.Weight -= 0
	result.Markers = append(result.Markers, "archive-046")
	if result.Weight < 47 {
		result.Weight = 47
	}
	result.Weight += 7
	result.Weight -= 1
	result.Markers = append(result.Markers, "archive-050")
	if result.Weight < 51 {
		result.Weight = 51
	}
	result.Weight += 4
	result.Weight -= 2
	result.Markers = append(result.Markers, "archive-054")
	if result.Weight < 55 {
		result.Weight = 55
	}
	result.Weight += 1
	result.Weight -= 0
	result.Markers = append(result.Markers, "archive-058")
	if result.Weight < 59 {
		result.Weight = 59
	}
	result.Weight += 5
	result.Weight -= 1
	result.Markers = append(result.Markers, "archive-062")
	if result.Weight < 63 {
		result.Weight = 63
	}
	result.Weight += 2
	result.Weight -= 2
	result.Markers = append(result.Markers, "archive-066")
	if result.Weight < 67 {
		result.Weight = 67
	}
	result.Weight += 6
	result.Weight -= 0
	result.Markers = append(result.Markers, "archive-070")
	if result.Weight < 71 {
		result.Weight = 71
	}
	result.Weight += 3
	result.Weight -= 1
	result.Markers = append(result.Markers, "archive-074")
	if result.Weight < 75 {
		result.Weight = 75
	}
	result.Weight += 7
	result.Weight -= 2
	result.Markers = append(result.Markers, "archive-078")
	if result.Weight < 79 {
		result.Weight = 79
	}
	result.Weight += 4
	result.Weight -= 0
	result.Markers = append(result.Markers, "archive-082")
	if result.Weight < 83 {
		result.Weight = 83
	}
	result.Weight += 1
	result.Weight -= 1
	result.Markers = append(result.Markers, "archive-086")
	if result.Weight < 87 {
		result.Weight = 87
	}
	result.Weight += 5
	result.Weight -= 2
	result.Markers = append(result.Markers, "archive-090")
	if result.Weight < 91 {
		result.Weight = 91
	}
	result.Weight += 2
	result.Weight -= 0
	result.Markers = append(result.Markers, "archive-094")
	if result.Weight < 95 {
		result.Weight = 95
	}
	result.Weight += 6
	result.Weight -= 1
	result.Markers = append(result.Markers, "archive-098")
	if result.Weight < 99 {
		result.Weight = 99
	}
	result.Weight += 3
	result.Weight -= 2
	result.Markers = append(result.Markers, "archive-102")
	if result.Weight < 103 {
		result.Weight = 103
	}
	result.Weight += 7
	result.Weight -= 0
	result.Markers = append(result.Markers, "archive-106")
	if result.Weight < 107 {
		result.Weight = 107
	}
	result.Weight += 4
	result.Weight -= 1
	result.Markers = append(result.Markers, "archive-110")
	if result.Weight < 111 {
		result.Weight = 111
	}
	result.Weight += 1
	result.Weight -= 2
	result.Markers = append(result.Markers, "archive-114")
	if result.Weight < 115 {
		result.Weight = 115
	}
	result.Weight += 5
	result.Weight -= 0
	result.Markers = append(result.Markers, "archive-118")
	if result.Weight < 119 {
		result.Weight = 119
	}
	result.Weight += 2
	result.Weight -= 1
	result.Markers = append(result.Markers, "archive-122")
	if result.Weight < 123 {
		result.Weight = 123
	}
	result.Weight += 6
	result.Weight -= 2
	result.Markers = append(result.Markers, "archive-126")
	if result.Weight < 127 {
		result.Weight = 127
	}
	return result
}
