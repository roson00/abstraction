package main

import "fmt"

// Abstraction
type (
	Computer interface {
		Start()
		Shutdown()
	}

	// Concrete type 1
	Laptop struct {
		Brand       string
		BatteryLife int
	}

	// Concrete type 2
	Desktop struct {
		Brand       string
		PowerSupply string
	}
)

// Implementing methods for Laptop
func (l Laptop) Start() {
	fmt.Println("Starting laptop:", l.Brand, "with battery life:", l.BatteryLife, "hours")
}

func (l Laptop) Shutdown() {
	fmt.Println("Shutting down laptop:", l.Brand)
}

// Implementing methods for Desktop
func (d Desktop) Start() {
	fmt.Println("Starting desktop:", d.Brand, "with power supply:", d.PowerSupply)
}

func (d Desktop) Shutdown() {
	fmt.Println("Shutting down desktop:", d.Brand)
}

func main() {
	// Create objects
	laptop := Laptop{
		Brand:       "HP",
		BatteryLife: 8,
	}

	desktop := Desktop{
		Brand:       "Dell",
		PowerSupply: "650W",
	}

	// Abstraction: both laptop and desktop are treated as Computer
	var comp Computer

	comp = laptop
	comp.Start()
	comp.Shutdown()

	comp = desktop
	comp.Start()
	comp.Shutdown()
}
