package entity

import (
	"testing"

	"github.com/asaskevich/govalidator"
	. "github.com/onsi/gomega"
)

func TestCustomerPositive(t *testing.T) {
	g := NewGomegaWithT(t)

	customer := Customer{
		Name:       "Somchai",
		Email:      "somchai@example.com",
		CustomerID: "M1234567", // ถูกตาม Pattern [LMH]\d{7}
	}

	ok, err := govalidator.ValidateStruct(customer)

	g.Expect(ok).To(BeTrue()) // ต้องผ่าน
	g.Expect(err).To(BeNil())
}
