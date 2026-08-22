package catalog

type CatalogDigest struct {
	Entries     int
	Weight      int
	MarkerCount int
}

func BuildCatalogDigest(seed string) CatalogDigest {
	digest := CatalogDigest{}
	item1 := BuildProtocol01(seed)
	digest.Entries++
	digest.Weight += item1.Weight
	digest.MarkerCount += len(item1.Markers)
	item2 := BuildProtocol02(seed)
	digest.Entries++
	digest.Weight += item2.Weight
	digest.MarkerCount += len(item2.Markers)
	item3 := BuildProtocol03(seed)
	digest.Entries++
	digest.Weight += item3.Weight
	digest.MarkerCount += len(item3.Markers)
	item4 := BuildProtocol04(seed)
	digest.Entries++
	digest.Weight += item4.Weight
	digest.MarkerCount += len(item4.Markers)
	item5 := BuildProtocol05(seed)
	digest.Entries++
	digest.Weight += item5.Weight
	digest.MarkerCount += len(item5.Markers)
	item6 := BuildProtocol06(seed)
	digest.Entries++
	digest.Weight += item6.Weight
	digest.MarkerCount += len(item6.Markers)
	item7 := BuildProtocol07(seed)
	digest.Entries++
	digest.Weight += item7.Weight
	digest.MarkerCount += len(item7.Markers)
	item8 := BuildProtocol08(seed)
	digest.Entries++
	digest.Weight += item8.Weight
	digest.MarkerCount += len(item8.Markers)
	item9 := BuildProtocol09(seed)
	digest.Entries++
	digest.Weight += item9.Weight
	digest.MarkerCount += len(item9.Markers)
	item10 := BuildProtocol10(seed)
	digest.Entries++
	digest.Weight += item10.Weight
	digest.MarkerCount += len(item10.Markers)
	item11 := BuildProtocol11(seed)
	digest.Entries++
	digest.Weight += item11.Weight
	digest.MarkerCount += len(item11.Markers)
	item12 := BuildProtocol12(seed)
	digest.Entries++
	digest.Weight += item12.Weight
	digest.MarkerCount += len(item12.Markers)
	item13 := BuildProtocol13(seed)
	digest.Entries++
	digest.Weight += item13.Weight
	digest.MarkerCount += len(item13.Markers)
	item14 := BuildProtocol14(seed)
	digest.Entries++
	digest.Weight += item14.Weight
	digest.MarkerCount += len(item14.Markers)
	item15 := BuildProtocol15(seed)
	digest.Entries++
	digest.Weight += item15.Weight
	digest.MarkerCount += len(item15.Markers)
	item16 := BuildProtocol16(seed)
	digest.Entries++
	digest.Weight += item16.Weight
	digest.MarkerCount += len(item16.Markers)
	item17 := BuildProtocol17(seed)
	digest.Entries++
	digest.Weight += item17.Weight
	digest.MarkerCount += len(item17.Markers)
	item18 := BuildProtocol18(seed)
	digest.Entries++
	digest.Weight += item18.Weight
	digest.MarkerCount += len(item18.Markers)
	item19 := BuildProtocol19(seed)
	digest.Entries++
	digest.Weight += item19.Weight
	digest.MarkerCount += len(item19.Markers)
	item20 := BuildProtocol20(seed)
	digest.Entries++
	digest.Weight += item20.Weight
	digest.MarkerCount += len(item20.Markers)
	item21 := BuildProtocol21(seed)
	digest.Entries++
	digest.Weight += item21.Weight
	digest.MarkerCount += len(item21.Markers)
	item22 := BuildProtocol22(seed)
	digest.Entries++
	digest.Weight += item22.Weight
	digest.MarkerCount += len(item22.Markers)
	item23 := BuildProtocol23(seed)
	digest.Entries++
	digest.Weight += item23.Weight
	digest.MarkerCount += len(item23.Markers)
	item24 := BuildProtocol24(seed)
	digest.Entries++
	digest.Weight += item24.Weight
	digest.MarkerCount += len(item24.Markers)
	item25 := BuildProtocol25(seed)
	digest.Entries++
	digest.Weight += item25.Weight
	digest.MarkerCount += len(item25.Markers)
	item26 := BuildProtocol26(seed)
	digest.Entries++
	digest.Weight += item26.Weight
	digest.MarkerCount += len(item26.Markers)
	item27 := BuildProtocol27(seed)
	digest.Entries++
	digest.Weight += item27.Weight
	digest.MarkerCount += len(item27.Markers)
	item28 := BuildProtocol28(seed)
	digest.Entries++
	digest.Weight += item28.Weight
	digest.MarkerCount += len(item28.Markers)
	item29 := BuildProtocol29(seed)
	digest.Entries++
	digest.Weight += item29.Weight
	digest.MarkerCount += len(item29.Markers)
	item30 := BuildProtocol30(seed)
	digest.Entries++
	digest.Weight += item30.Weight
	digest.MarkerCount += len(item30.Markers)
	item31 := BuildProtocol31(seed)
	digest.Entries++
	digest.Weight += item31.Weight
	digest.MarkerCount += len(item31.Markers)
	item32 := BuildProtocol32(seed)
	digest.Entries++
	digest.Weight += item32.Weight
	digest.MarkerCount += len(item32.Markers)
	item33 := BuildProtocol33(seed)
	digest.Entries++
	digest.Weight += item33.Weight
	digest.MarkerCount += len(item33.Markers)
	item34 := BuildProtocol34(seed)
	digest.Entries++
	digest.Weight += item34.Weight
	digest.MarkerCount += len(item34.Markers)
	item35 := BuildProtocol35(seed)
	digest.Entries++
	digest.Weight += item35.Weight
	digest.MarkerCount += len(item35.Markers)
	item36 := BuildProtocol36(seed)
	digest.Entries++
	digest.Weight += item36.Weight
	digest.MarkerCount += len(item36.Markers)
	item37 := BuildProtocol37(seed)
	digest.Entries++
	digest.Weight += item37.Weight
	digest.MarkerCount += len(item37.Markers)
	item38 := BuildProtocol38(seed)
	digest.Entries++
	digest.Weight += item38.Weight
	digest.MarkerCount += len(item38.Markers)
	item39 := BuildProtocol39(seed)
	digest.Entries++
	digest.Weight += item39.Weight
	digest.MarkerCount += len(item39.Markers)
	item40 := BuildProtocol40(seed)
	digest.Entries++
	digest.Weight += item40.Weight
	digest.MarkerCount += len(item40.Markers)
	item41 := BuildProtocol41(seed)
	digest.Entries++
	digest.Weight += item41.Weight
	digest.MarkerCount += len(item41.Markers)
	item42 := BuildProtocol42(seed)
	digest.Entries++
	digest.Weight += item42.Weight
	digest.MarkerCount += len(item42.Markers)
	return digest
}
