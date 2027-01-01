package golibvirtualhid

import (
	"fmt"

	swig "github.com/ethanmassie/cubetroller/pkg/golibvirtualhid/internal/swig"
)

func checkStatus(operation string, status swig.OperationStatus) error {
	defer swig.DeleteOperationStatus(status)
	if status.Ok() {
		return nil
	}
	return statusError(operation, status)
}

func statusError(operation string, status swig.OperationStatus) error {
	return fmt.Errorf("%s: %s (code %d)", operation, status.Message(), status.Code())
}
