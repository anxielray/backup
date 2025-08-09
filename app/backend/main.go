package main

import (
	"log"
	"os"

	"github.com/gofiber/fiber/v2"
)

func main() {
	app := fiber.New()

	// Serve static files from the React build folder
	app.Static("/", "../frontend/build")

	// Redirect root "/" to "/health"
	app.Get("/", func(c *fiber.Ctx) error {
		return c.Redirect("/api/health")
	})
	// app.Get("/health", func(c *fiber.Ctx) error {
	// 	return c.SendFile("../frontend/build/index.html")
	// })
	// Artistic Health Page
	app.Get("/api/health", func(c *fiber.Ctx) error {
		html := `
		<!DOCTYPE html>
		<html lang="en">
		<head>
			<meta charset="UTF-8">
			<meta name="viewport" content="width=device-width, initial-scale=1.0">
			<title>Solar System Simulation</title>
			<style>
				body {
					margin: 0;
					height: 100vh;
					background: radial-gradient(circle at center, #000014 40%, #000010 100%);
					display: flex;
					align-items: center;
					justify-content: center;
					overflow: hidden;
					perspective: 1000px;
				}

				/* Stars background */
				body::before {
					content: "";
					position: absolute;
					width: 200%;
					height: 200%;
					background: transparent url('https://www.transparenttextures.com/patterns/stardust.png') repeat;
					animation: starMove 200s linear infinite;
					opacity: 0.6;
				}
				@keyframes starMove {
					from { transform: translate(0, 0); }
					to { transform: translate(-500px, -500px); }
				}

				.solar-system {
					position: relative;
					width: 800px;
					height: 800px;
					transform-style: preserve-3d;
					transform: rotateX(20deg);
				}

				.sun {
					position: absolute;
					width: 100px;
					height: 100px;
					background: radial-gradient(circle, #ffdd00, #ff8800);
					border-radius: 50%;
					top: 50%;
					left: 50%;
					transform: translate(-50%, -50%);
					box-shadow: 0 0 40px 20px rgba(255, 204, 0, 0.8);
					z-index: 10;
				}

				.orbit {
					position: absolute;
					border: 1px dashed rgba(255, 255, 255, 0.15);
					border-radius: 50%;
					top: 50%;
					left: 50%;
					transform: translate(-50%, -50%);
					animation: rotate infinite linear;
					transform-style: preserve-3d;
				}

				.earth-orbit { width: 220px; height: 220px; animation-duration: 10s; }
				.mars-orbit { width: 300px; height: 300px; animation-duration: 17s; }
				.jupiter-orbit { width: 450px; height: 450px; animation-duration: 30s; }
				.saturn-orbit { width: 580px; height: 580px; animation-duration: 40s; }

				.planet {
					position: absolute;
					top: 50%;
					left: 0;
					transform: translate(-50%, -50%);
					border-radius: 50%;
					box-shadow: 0 0 20px rgba(255, 255, 255, 0.3);
				}

				.earth {
					width: 24px;
					height: 24px;
					background: radial-gradient(circle, #1e90ff, #001f4d);
					box-shadow: 0 0 10px rgba(30, 144, 255, 0.7);
				}

				.mars {
					width: 18px;
					height: 18px;
					background: radial-gradient(circle, #ff4500, #7a1f00);
					box-shadow: 0 0 10px rgba(255, 69, 0, 0.7);
				}

				.jupiter {
					width: 50px;
					height: 50px;
					background: radial-gradient(circle, #d2b48c, #8b4513);
					box-shadow: 0 0 15px rgba(210, 180, 140, 0.6);
				}

				/* Saturn with rings */
				.saturn-container {
					position: absolute;
					top: 50%;
					left: 0;
					transform: translate(-50%, -50%);
				}
				.saturn {
					width: 40px;
					height: 40px;
					background: radial-gradient(circle, #deb887, #8b5a2b);
					border-radius: 50%;
					box-shadow: 0 0 15px rgba(222, 184, 135, 0.6);
					position: relative;
					z-index: 2;
				}
				.rings {
					position: absolute;
					width: 70px;
					height: 20px;
					border: 3px solid rgba(222, 184, 135, 0.7);
					border-radius: 50%;
					top: 50%;
					left: 50%;
					transform: translate(-50%, -50%) rotateX(65deg);
					z-index: 1;
				}

				@keyframes rotate {
					from { transform: translate(-50%, -50%) rotate(0deg); }
					to { transform: translate(-50%, -50%) rotate(360deg); }
				}
			</style>
		</head>
		<body>
			<div class="solar-system">
				<div class="sun"></div>

				<div class="orbit earth-orbit">
					<div class="planet earth"></div>
				</div>

				<div class="orbit mars-orbit">
					<div class="planet mars"></div>
				</div>

				<div class="orbit jupiter-orbit">
					<div class="planet jupiter"></div>
				</div>

				<div class="orbit saturn-orbit">
					<div class="saturn-container">
						<div class="saturn"></div>
						<div class="rings"></div>
					</div>
				</div>
			</div>
		</body>
		</html>
		`

		return c.Type("html").SendString(html)
	})

	// Use PORT env variable for Google Cloud Run
	port := os.Getenv("PORT")
	if port == "" {
		port = "33333"
	}

	log.Printf("Server listening on port %s", port)
	log.Fatal(app.Listen(":" + port))
}
