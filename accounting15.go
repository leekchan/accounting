// +build go1.5

package accounting

import (
	"math/big"
)

// FormatMoneyBigFloat only supports *big.Float value. It is faster than FormatMoney,
// because it does not do any runtime type evaluation.
func (accounting *Accounting) FormatMoneyBigFloat(value *big.Float) string {
	accounting.init()
	return accounting.formatMoneyString(value.Text('f', accounting.Precision))
}
