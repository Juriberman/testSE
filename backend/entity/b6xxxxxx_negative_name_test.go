package entity

import (
	"testing"
	"github.com/asaskevich/govalidator"
	. "github.com/onsi/gomega"
)

func TestNameNotBlank(t *testing.T) {
	g := NewGomegaWithT(t)

	customer := Customer{
		Name:       "", // ผิดเงื่อนไข: ต้องไม่เป็นค่าว่าง
		Email:      "somchai@example.com",
		CustomerID: "L1234567",
	}

	ok, err := govalidator.ValidateStruct(customer)

	g.Expect(ok).ToNot(BeTrue()) // ต้องไม่ผ่าน
	g.Expect(err).ToNot(BeNil())
	g.Expect(err.Error()).To(Equal("Name cannot be blank"))
}