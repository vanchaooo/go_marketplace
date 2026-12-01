package handler

import (
	"errors"
	"log"
	"net/http"
	"strconv"

	"github.com/vanchaooo/go-marketplace/internal/service"
)

func parseInt64(r *http.Request, path string) (int64, error) {
	return strconv.ParseInt(r.PathValue(path), 10, 64)
}

func handleServiceErrors(w http.ResponseWriter, err error) {
	switch {
		case
			errors.Is(err, service.ErrInvalidID),
			errors.Is(err, service.ErrInvalidName),
			errors.Is(err, service.ErrInvalidPrice),
			errors.Is(err, service.ErrInvalidStock),
			errors.Is(err, service.ErrAmountNegative),
			errors.Is(err, service.ErrInvalidQuantity):
			writeError(w, http.StatusBadRequest, err.Error())
	
		case
			errors.Is(err, service.ErrUserNotFound),
			errors.Is(err, service.ErrProductNotFound),
			errors.Is(err, service.ErrWalletNotFound),
			errors.Is(err, service.ErrCartItemNotFound),
			errors.Is(err, service.ErrOrderNotFound):
			writeError(w, http.StatusNotFound, err.Error())

		case 
			errors.Is(err, service.ErrInvalidCredentials),
			errors.Is(err, service.ErrInvalidToken):
			writeError(w, http.StatusUnauthorized, err.Error())

		case 
			errors.Is(err, service.ErrEmailTaken),
			errors.Is(err, service.ErrOrderNotCancellable):
			writeError(w, http.StatusConflict, err.Error())

		case 
			errors.Is(err, service.ErrInvalidEmail),
			errors.Is(err, service.ErrInvalidPassword):
			writeError(w, http.StatusBadRequest, err.Error())

		case
			errors.Is(err, service.ErrInsufficientFunds),
			errors.Is(err, service.ErrNotEnoughStock),
			errors.Is(err, service.ErrCartIsEmpty):
			writeError(w, http.StatusUnprocessableEntity, err.Error())

		default:
			log.Println("internal error:", err)
			writeError(w, http.StatusInternalServerError, "внутренняя ошибка")
	}
}