// common.go
package main

import "fmt"

// Clothing เป็น base (abstraction)
type Clothing struct {
	id    int
	Name  string  // exported
	price float64 // unexported (encapsulation)
}

func (c *Clothing) GetPrice() float64 { return c.price }
func (c *Clothing) SetPrice(p float64) { c.price = p }
func (c *Clothing) Wear() { fmt.Printf("%s is worn.\n", c.Name) }

// Shirt สืบทอด/ขยาย Clothing
type Shirt struct {
	Clothing        // embedded (composition)
	Size     string
	Color    string
	Material string
}

func NewShirt(id int, name, size, color, material string, price float64) *Shirt {
	s := &Shirt{
		Clothing: Clothing{id: id, Name: name, price: price},
		Size: size, Color: color, Material: material,
	}
	return s
}

func (s *Shirt) Fold() { fmt.Printf("Folding %s (%s)\n", s.Name, s.Size) }
func (s *Shirt) Wash() { fmt.Printf("Washing %s made of %s\n", s.Name, s.Material) }
