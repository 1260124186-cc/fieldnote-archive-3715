package catalog

type Protocol struct {
	Code     string
	Label    string
	Priority int
}

func ProtocolIndex() []Protocol {
	return []Protocol{{Code: "avian", Label: "鸟类观察", Priority: 1}, {Code: "botany", Label: "植物观察", Priority: 2}, {Code: "insect", Label: "昆虫观察", Priority: 3}}
}
