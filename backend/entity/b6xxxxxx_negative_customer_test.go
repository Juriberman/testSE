package entity

import (
	"testing"
	"github.com/asaskevich/govalidator"
	. "github.com/onsi/gomega"
)

func TestID(t *testing.T) {
	g := NewGomegaWithT(t)

	customer := Customer {
		Name: "Djokovic",
		Email: "djokovic@gmail.com",
		CustomerID: "J1234567",
	}
	
	ok, err := govalidator.ValidateStruct(customer)

	g.Expect(ok).To(BeFalse())
	g.Expect(err).NotTo(BeNil())
	g.Expect(err.Error()).To(Equal("CustomerID is invalid"))
}