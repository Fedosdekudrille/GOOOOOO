package main

import (
	"math"
	"unicode"
)

// It's suboptimal, unclear and defenitly needs refactoring, even more by the time I finish, but it will work out cause I never give up
type unefInsertUsage struct {
	TwoT int
	OneT int
}

func strongPasswordChecker(password string) (res int) {
	pl := len(password)
	ins := true
	var dCh int
	if pl < 6 {
		res = 6 - pl
		dCh = res
	} else if pl > 20 {
		res = pl - 20
		ins = false
		dCh = 0
	}
	repCh := res
	var prevS rune
	var sRep int
	var (
		hasLowercase = false
		hasUppercase bool
		hasDigit     bool
	)
	d := 3
	var unef unefInsertUsage
	for _, symbol := range password {
		switch {
		case !hasLowercase && unicode.IsLower(symbol):
			hasLowercase = true
			d--
		case !hasUppercase && unicode.IsUpper(symbol):
			hasUppercase = true
			d--
		case !hasDigit && unicode.IsDigit(symbol):
			hasDigit = true
			d--
		}
		if symbol != prevS {
			prevS = symbol
			handleRowNums(&unef, sRep, &repCh, ins, &res, &dCh)
			// if sRep >= 3{
			//     sRep -= 2
			//     var s int
			//     if ins{
			//         s = int(math.Ceil(float64(sRep) / 2))
			//     } else{
			//         s = sRep
			//     }
			//     dist += s
			//     outcome = append(outcome, [sRep, s])
			//     if ins{
			//         s := int(math.Ceil((float64(sRep) - 2) / 2))
			//         if s > repCh{
			//             s = repCh
			//         }
			//         repCh -= s
			//         sRep -= s
			//         if sRep >= 3{
			//             res += int(math.Ceil((float64(sRep) - 2) / 3))
			//         }
			//     } else{
			//         if sRep - repCh <= 2{
			//             repCh = sRep - 2
			//             sRep = 2
			//         }
			//         if sRep >= 3{
			//             res += int(math.Ceil((float64(sRep) - 2) / 3))
			//         }
			//     }
			// }
			sRep = 0
		}
		sRep += 1
	}
	handleRowNums(&unef, sRep, &repCh, ins, &res, &dCh)
	// if dist >= repCh{
	//     for i:=len(outcome) - 1; i >= 0; i--{
	//         if ins{
	//             for outcome[i][1] > 2{
	//                 if outcome[i][1] % 2 == 0 && repCh > 0{
	//                     outcome[i][0] += 2
	//                 } else if outcome[i][1] % 3 == 0{
	//                     if partUnef{
	//                         unef += 1
	//                         partUnef = false
	//                     } else{
	//                         partUnef = true
	//                     }
	//                 }

	//             }
	//             partUnef = false
	//         }
	//     }
	// }
	if repCh > 1 {
		var ch int
		if ins {
			ch = repCh / 3
			if unef.TwoT < ch {
				ch = unef.TwoT
			}
			repCh -= ch * 3
			res -= 2 * ch

			ch = repCh / 2
			if unef.OneT < ch {
				ch = unef.OneT
			}
			res -= ch
		} else {
			ch = repCh / 2
			if unef.OneT < ch {
				ch = unef.OneT
			}
			repCh -= ch * 2
			res -= ch

			ch = repCh / 3
			if unef.TwoT < ch {
				ch = unef.TwoT
			}
			res -= ch
			dCh -= ch
		}
	}
	if dCh < d {
		res += d
	}

	return res
}

func handleRowNums(unef *unefInsertUsage, sRep int, repCh *int, ins bool, res *int, dCh *int) { // better use struct, i know
	if sRep >= 3 {
		sRep -= 2
		for sRep > 0 {
			if sRep%3 == 0 || *repCh <= 0 {
				if ins {
					t := int(math.Ceil(float64(sRep) / 2))
					if t%6 != 0 {
						unef.OneT++
					}
					unef.TwoT += int(math.Floor(float64(t / 6)))
				} else {
					unef.TwoT += sRep
				}
				s := int(math.Ceil(float64(sRep) / 3))
				*dCh += s
				*res += s
				sRep -= 3
				break
			} else if ins {
				sRep -= 2
				*repCh--
				*dCh++
			} else {
				if sRep%3 == 1 {
					sRep--
					*repCh--
				} else {
					*res += 1
					sRep -= 3
					unef.OneT += 1
				}
			}
		}
		// for i := 0; i < len(outcome); i++{
		//     if outcome[i][0] > s{
		//         outcome = append(outcome[:i+1], [2]int{s, sRep}, outcome[:i])
		//         break
		//     }
		//     if i == len(outcome) - 1{
		//         outcome = append(outcome[:i+1], [2]int{s, sRep}, outcome[:i])
		//     }
		// }
	}
}
