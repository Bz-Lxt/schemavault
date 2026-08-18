package wal

// FilterOp 返回指定操作类型的记录，不改原切片。
func FilterOp(recs []Record, op string) []Record {
	out := make([]Record, 0, len(recs))
	for _, rec := range recs {
		if rec.Op == op {
			out = append(out, rec)
		}
	}
	return out
}

// FilterSubject 返回指定主题的记录。
func FilterSubject(recs []Record, subject string) []Record {
	out := make([]Record, 0, len(recs))
	for _, rec := range recs {
		if rec.Subject == subject {
			out = append(out, rec)
		}
	}
	return out
}

// LastSeq 返回记录切片中的最大序号，空切片返回 0。
func LastSeq(recs []Record) uint64 {
	var n uint64
	for _, rec := range recs {
		if rec.Seq > n {
			n = rec.Seq
		}
	}
	return n
}

// LastRegister 返回主题 subject 的最后一条登记记录，无则返回零值与 false。
func LastRegister(recs []Record, subject string) (Record, bool) {
	var last Record
	found := false
	for _, rec := range recs {
		if rec.Op == OpRegister && rec.Subject == subject {
			if !found || rec.Seq > last.Seq {
				last = rec
				found = true
			}
		}
	}
	return last, found
}

// RegisterRecords 返回所有登记记录，按序号升序。
func RegisterRecords(recs []Record) []Record {
	out := FilterOp(recs, OpRegister)
	sortBySeq(out)
	return out
}

// sortBySeq 原地对记录按序号升序排序（简单插入排序，记录数不大）。
func sortBySeq(recs []Record) {
	for i := 1; i < len(recs); i++ {
		for j := i; j > 0 && recs[j-1].Seq > recs[j].Seq; j-- {
			recs[j-1], recs[j] = recs[j], recs[j-1]
		}
	}
}
