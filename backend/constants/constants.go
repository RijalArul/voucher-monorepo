package constants

// SeatCount is the number of seats generated per voucher.
// Read this everywhere instead of hardcoding the number: the seats live in the
// voucher_seats child table, so changing this value needs no schema change.
const SeatCount = 3
