include config.env

run:
	go run server/*.go


run_queue_consumer:
	go run consumer/*go