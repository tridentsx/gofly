package field

import "testing"

func TestClubObstacles(t *testing.T) {
	for _, p := range [][3]float64{{ClubFront - 4, ClubZ, 4.4}, {ClubBack + 1, ClubZ - 6, 2}, {ToiletX, ToiletZ, 2.2}, {-21, -5, 3}, {-21 + 1.54, -5 + 1.54, 1}} {
		if !Obstacle(p[0], p[1], p[2]) {
			t.Error("missed structure", p)
		}
	}
	for _, p := range [][3]float64{{-38, 36, 1}, {ClubFront - 4, ClubZ, 4.6}, {ClubFront - 4, ClubZ - 6, 3.5}, {-40, 25, 1}, {ToiletX, ToiletZ, 2.4}, {-21, -5, 1.5}, {-21, -5, 3.2}, {22, 0, 0}} {
		if Obstacle(p[0], p[1], p[2]) {
			t.Error("unexpected obstacle", p)
		}
	}
}
