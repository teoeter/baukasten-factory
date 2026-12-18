package app

import (
	"fmt"
	"net/http"
	"os"
)

// ReceiptHandler serves the receipt of the order that the request names.
func ReceiptHandler(w http.ResponseWriter, r *http.Request) {
	name := r.URL.Query().Get("order")
	data, err := os.ReadFile("receipts/" + name)
	if err != nil {
		http.Error(w, fmt.Sprintf("cannot read receipts/%s: %v", name, err), http.StatusInternalServerError)
		return
	}
	w.Write(data)
}
