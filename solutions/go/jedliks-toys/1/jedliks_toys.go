package jedlik

import "fmt"

// Drive moves the car forward if it has enough battery for one drive.
func (car *Car) Drive() {
	if car.battery >= car.batteryDrain {
		car.distance += car.speed
		car.battery -= car.batteryDrain
	}
}

// DisplayDistance returns the distance shown on the car's display.
func (car *Car) DisplayDistance() string {
	return fmt.Sprintf("Driven %d meters", car.distance)
}

// DisplayBattery returns the battery charge shown on the car's display.
func (car *Car) DisplayBattery() string {
	return fmt.Sprintf("Battery at %d%%", car.battery)
}

// CanFinish reports whether the car can cover the track with its remaining battery.
func (car *Car) CanFinish(trackDistance int) bool {
	if trackDistance <= 0 {
		return true
	}
	if car.batteryDrain == 0 {
		return car.speed > 0
	}
	return (car.battery/car.batteryDrain)*car.speed >= trackDistance
}
