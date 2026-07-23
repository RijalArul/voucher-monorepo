package controllers

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"

	"voucher-backend/helpers"
	"voucher-backend/models"
	"voucher-backend/types"
)

// HandleGetAircrafts serves GET /api/aircrafts: the master seat layouts the
// frontend uses to render its seat map.
func HandleGetAircrafts(c *gin.Context) {
	aircrafts, err := models.GetAllAircrafts()
	if err != nil {
		helpers.WriteError(c, http.StatusInternalServerError, "failed to load aircrafts")
		return
	}

	helpers.WriteJSON(c, http.StatusOK, aircrafts)
}

// HandleCheck serves POST /api/check: whether a voucher already covers this
// flight and date.
func HandleCheck(c *gin.Context) {
	var req types.CheckRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		helpers.WriteError(c, http.StatusBadRequest, "invalid JSON body")
		return
	}

	if err := helpers.ValidateCheckRequest(req); err != nil {
		helpers.WriteError(c, http.StatusBadRequest, err.Error())
		return
	}

	exists, err := models.CheckExists(req.FlightNumber, req.Date)
	if err != nil {
		helpers.WriteError(c, http.StatusInternalServerError, "failed to check voucher")
		return
	}

	helpers.WriteJSON(c, http.StatusOK, types.CheckResponse{Exists: exists})
}

// HandleGenerate serves POST /api/generate: assign seats and persist the voucher.
func HandleGenerate(c *gin.Context) {
	var req types.GenerateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		helpers.WriteError(c, http.StatusBadRequest, "invalid JSON body")
		return
	}

	if err := helpers.ValidateGenerateRequest(req); err != nil {
		helpers.WriteError(c, http.StatusBadRequest, err.Error())
		return
	}

	aircraft, err := models.GetAircraftByCode(req.Aircraft)
	if errors.Is(err, models.ErrAircraftNotFound) {
		helpers.WriteError(c, http.StatusBadRequest, "unknown aircraft type")
		return
	}
	if err != nil {
		helpers.WriteError(c, http.StatusInternalServerError, "failed to load aircraft")
		return
	}

	// Cheap pre-check for the common case; the UNIQUE index below is what makes
	// the rule hold when two requests race past this point.
	exists, err := models.CheckExists(req.FlightNumber, req.Date)
	if err != nil {
		helpers.WriteError(c, http.StatusInternalServerError, "failed to check voucher")
		return
	}
	if exists {
		helpers.WriteError(c, http.StatusConflict, models.ErrVoucherExists.Error())
		return
	}

	seats, err := helpers.GenerateSeats(aircraft)
	if err != nil {
		helpers.WriteError(c, http.StatusBadRequest, err.Error())
		return
	}

	voucher := types.Voucher{
		CrewName:     req.Name,
		CrewID:       req.ID,
		FlightNumber: req.FlightNumber,
		FlightDate:   req.Date,
		AircraftType: aircraft.Code,
	}

	voucherID, err := models.CreateVoucher(voucher, seats)
	if errors.Is(err, models.ErrVoucherExists) {
		helpers.WriteError(c, http.StatusConflict, models.ErrVoucherExists.Error())
		return
	}
	if err != nil {
		helpers.WriteError(c, http.StatusInternalServerError, "failed to save voucher")
		return
	}

	// Read the seats back in position order rather than echoing the generated
	// slice, so the response matches exactly what was persisted.
	persisted, err := models.GetSeatsByVoucherID(voucherID)
	if err != nil {
		helpers.WriteError(c, http.StatusInternalServerError, "failed to load seats")
		return
	}

	helpers.WriteJSON(c, http.StatusOK, types.GenerateResponse{
		Success: true,
		Seats:   persisted,
	})
}
