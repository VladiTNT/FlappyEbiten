package physics

func ApplyGravity(body *Body, force, maxVelocity float64) {
	if body.VelY < maxVelocity {
		if body.VelY > maxVelocity-force {
			body.VelY = maxVelocity
		}

		body.VelY += force
	}
}
