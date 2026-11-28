package service

import (
	"errors"
	"testing"
	"time"

	"github.com/caesar-john/vanessa-laundry-project/internal/model"
	"github.com/caesar-john/vanessa-laundry-project/internal/repository"
	"golang.org/x/crypto/bcrypt"
)

func TestValidateOrderRequiresDeliveryAddressAndExclusiveCustomer(t *testing.T) {
	customer := &model.Customer{Name: "Pelanggan", Phone: "08123456789"}
	items := []repository.SelectedItem{{ServiceID: 1, QuantityHundredths: 200}}
	if err := ValidateOrder(0, customer, "Antar", "", "", items); err == nil {
		t.Fatal("alamat antar kosong harus ditolak")
	}
	if err := ValidateOrder(1, customer, "Ambil", "", "", items); err == nil {
		t.Fatal("pelanggan terdaftar dan pelanggan baru sekaligus harus ditolak")
	}
	if err := ValidateOrder(1, nil, "Ambil", "", "", items); err != nil {
		t.Fatalf("order pelanggan terdaftar valid: %v", err)
	}
}

func TestValidatePaymentSupportsPartialAndRejectsOverpayment(t *testing.T) {
	today := time.Date(2026, time.November, 28, 0, 0, 0, 0, time.FixedZone("WIB", 7*60*60))
	if err := ValidatePayment("2026-11-28", "Tunai", 4000, "", 10000, today); err != nil {
		t.Fatalf("pembayaran sebagian yang valid ditolak: %v", err)
	}
	if err := ValidatePayment("2026-11-28", "Tunai", 10000, "", 10000, today); err != nil {
		t.Fatalf("pelunasan tepat sesuai sisa ditolak: %v", err)
	}
	if err := ValidatePayment("2026-11-28", "Transfer", 10001, "", 10000, today); !errors.Is(err, ErrPaymentExceedsBalance) {
		t.Fatalf("kelebihan bayar = %v; want ErrPaymentExceedsBalance", err)
	}
	for _, test := range []struct {
		date   string
		method string
		amount int64
		note   string
	}{
		{"2026-11-29", "Tunai", 1, ""},
		{"2026-11-28", "QRIS", 1, ""},
		{"2026-11-28", "Tunai", 0, ""},
		{"2026-11-28", "Tunai", 1, string(make([]byte, 101))},
	} {
		if err := ValidatePayment(test.date, test.method, test.amount, test.note, 10000, today); err == nil {
			t.Errorf("pembayaran tidak valid seharusnya ditolak: %+v", test)
		}
	}
}

func TestValidateExpenseRequiresMachineForServiceCategory(t *testing.T) {
	today := time.Date(2026, time.November, 28, 0, 0, 0, 0, time.FixedZone("WIB", 7*60*60))
	if err := ValidateExpense("2026-11-28", 4, 0, 50000, "Servis", "Servis Mesin", today); err == nil {
		t.Fatal("servis mesin tanpa mesin harus ditolak")
	}
	if err := ValidateExpense("2026-11-28", 4, 1, 50000, "Servis", "Servis Mesin", today); err != nil {
		t.Fatalf("servis dengan mesin harus valid: %v", err)
	}
	if err := ValidateExpense("2026-11-28", 1, 1, 50000, "Beli bahan", "Bahan", today); err == nil {
		t.Fatal("kategori selain servis tidak boleh mengikat mesin")
	}
	if err := ValidateExpense("2026-11-29", 1, 0, 50000, "Beli bahan", "Bahan", today); err == nil {
		t.Fatal("tanggal pengeluaran masa depan harus ditolak")
	}
	if err := ValidateExpense("2026-11-28", 99, 0, 50000, "Pengeluaran", "", today); err == nil {
		t.Fatal("kategori yang tidak terdaftar harus ditolak")
	}
}

func TestValidateOrderRejectsInvalidQuantity(t *testing.T) {
	tests := []int64{0, -1, 1000000}
	for _, quantity := range tests {
		err := ValidateOrder(1, nil, "Ambil", "", "",
			[]repository.SelectedItem{{ServiceID: 1, QuantityHundredths: quantity}})
		if err == nil {
			t.Errorf("jumlah %v seharusnya ditolak", quantity)
		}
	}
}

func TestHashPasswordStoresOnlyBcryptHash(t *testing.T) {
	password := "password-lokal-yang-kuat"
	hash, err := HashPassword(password)
	if err != nil {
		t.Fatal(err)
	}
	if hash == password {
		t.Fatal("password tersimpan tanpa hash")
	}
	if err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(password)); err != nil {
		t.Fatalf("hash tidak dapat diverifikasi: %v", err)
	}
	if _, err := HashPassword("short"); err == nil {
		t.Fatal("password pendek harus ditolak")
	}
}
