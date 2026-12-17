package wallet_test

import (
	"fmt"

	"github.com/XRPLF/xrpl-go/xrpl/wallet"
)

func ExampleFromMnemonic() {
	// Public test vector. Never fund this address.
	const words = "assault rare scout seed design extend noble drink talk control guitar quote"
	w, err := wallet.FromMnemonic(words, nil)
	if err != nil {
		fmt.Println(err)
		return
	}

	// Compare the address with the one you funded before signing.
	// Keep the mnemonic for recovery. This constructor leaves Seed empty.
	fmt.Println(w.GetAddress())
	fmt.Printf("Family seed: %q\n", w.Seed)
	// Output:
	// rJUr92pXcNtH6PtFfbRhHCo469XmPrbTJU
	// Family seed: ""
}
