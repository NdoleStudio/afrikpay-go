package afrikpay

import (
	"encoding/json"
	"fmt"
	"testing"

	"github.com/NdoleStudio/afrikpay-go/internal/stubs"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestTransactionStatusResponse_DecodesReferenceToken(t *testing.T) {
	response := new(TransactionStatusResponse)

	err := json.Unmarshal(stubs.ENEOPrepaidResponse(), response)

	require.NoError(t, err)
	require.NotNil(t, response.Result)
	assert.Equal(t, "8844-9878-2415-5207-7373", response.Result.Reference.Token)
}

func TestTransactionStatusResponse_IsNotPerformed(t *testing.T) {
	tests := []struct {
		name            string
		code            int
		message         string
		resultErrorCode *int
		expected        bool
	}{
		{name: "response code 51314", code: 51314, expected: true},
		{name: "response code 40618", code: 40618, expected: true},
		{name: "system response mismatch", message: "System response mismatch", expected: true},
		{name: "transaction not found", message: "Transaction not found", expected: true},
		{name: "result error code 40618", resultErrorCode: intPointer(40618), expected: true},
		{name: "result error code 51314", resultErrorCode: intPointer(51314), expected: true},
		{name: "result error code 40614", resultErrorCode: intPointer(40614), expected: true},
		{name: "result error code 50413", resultErrorCode: intPointer(50413), expected: true},
		{name: "successful response", code: 200, message: "success", expected: false},
		{name: "unknown result error code", resultErrorCode: intPointer(500), expected: false},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			response := &TransactionStatusResponse{
				Code:    test.code,
				Message: test.message,
			}

			if test.resultErrorCode != nil {
				err := json.Unmarshal(
					[]byte(fmt.Sprintf(`{"result":{"errorCode":%d}}`, *test.resultErrorCode)),
					response,
				)
				require.NoError(t, err)
			}

			assert.Equal(t, test.expected, response.IsNotPerformed())
		})
	}
}

func intPointer(value int) *int {
	return &value
}
