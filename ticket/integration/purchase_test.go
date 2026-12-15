package integration

import (
	"bytes"
	"encoding/json"
	"fmt"
	"image/png"
	"io"
	"net/http"
	"os"
	"testing"
	"time"

	"github.com/makiuchi-d/gozxing"
	"github.com/makiuchi-d/gozxing/qrcode"
	"github.com/stretchr/testify/require"
)

// Запускается только командой make demo. Создаёт собственный зал и заказ.
func TestPurchase(t *testing.T) {
	if os.Getenv("TICKETFLOW_DEMO") != "1" {
		t.Skip("run make demo")
	}
	base := func(service, port string) string {
		if url := os.Getenv(service + "_URL"); url != "" {
			return url
		}
		return "http://127.0.0.1:" + port
	}
	catalog, booking, ticket := base("CATALOG", "8080"), base("BOOKING", "8082"), base("TICKET", "8083")
	client := http.Client{Timeout: 20 * time.Second}
	type body = map[string]any
	call := func(url string, payload body, expected int) []byte {
		t.Helper()
		method := "GET"
		var data []byte
		if payload != nil {
			method = "POST"
			var err error
			data, err = json.Marshal(payload)
			require.NoError(t, err)
		}
		req, err := http.NewRequestWithContext(t.Context(), method, url, bytes.NewReader(data))
		require.NoError(t, err)
		req.Header.Set("Content-Type", "application/json")
		res, err := client.Do(req)
		require.NoError(t, err)
		defer res.Body.Close()
		result, err := io.ReadAll(res.Body)
		require.NoError(t, err)
		require.Equal(t, expected, res.StatusCode, "%s %s: %s", method, url, result)
		return result
	}
	create := func(url string, data body) string {
		t.Helper()
		var result struct{ ID string }
		require.NoError(t, json.Unmarshal(call(url, data, 200), &result))
		require.NotEmpty(t, result.ID)
		return result.ID
	}
	hall := create(catalog+"/halls", body{"name": "Демо-зал", "address": "Мира, 10"})
	call(catalog+"/seats", body{"seats": []body{{"hallId": hall, "row": 1, "number": 1}, {"hallId": hall, "row": 1, "number": 2}}}, 200)
	event := create(catalog+"/events", body{"name": "Джазовый концерт", "hallId": hall, "startTime": time.Now().UTC().Add(24 * time.Hour), "status": "PUBLISHED", "price": 150000})
	var seats struct{ Seats []struct{ ID string } }
	require.NoError(t, json.Unmarshal(call(catalog+"/events/"+event+"/seats", nil, 200), &seats))
	require.Len(t, seats.Seats, 2)
	ids := []string{seats.Seats[0].ID, seats.Seats[1].ID}
	order := create(booking+"/orders", body{"userId": 3, "eventId": event, "seatIds": ids})
	call(booking+"/orders", body{"userId": 4, "eventId": event, "seatIds": ids}, 409)
	var payment struct {
		Published bool
		Amount    string
	}
	require.NoError(t, json.Unmarshal(call(booking+"/orders/"+order+"/pay", body{"userId": 3}, 200), &payment))
	require.True(t, payment.Published)
	require.Equal(t, "300000", payment.Amount)
	listURL := ticket + "/orders/" + order + "/tickets?userId=3"
	var list struct {
		Tickets []struct{ ID, SeatID, Status string }
	}
	deadline := time.Now().Add(30 * time.Second)
	for {
		require.NoError(t, json.Unmarshal(call(listURL, nil, 200), &list))
		if len(list.Tickets) == 2 {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("не дождались билетов")
		}
		time.Sleep(250 * time.Millisecond)
	}
	qrURL := func(id string) string { return fmt.Sprintf("%s/tickets/%s/qr?userId=3", ticket, id) }
	require.Equal(t, ids, []string{list.Tickets[0].SeatID, list.Tickets[1].SeatID})
	img, err := png.Decode(bytes.NewReader(call(qrURL(list.Tickets[0].ID), nil, 200)))
	require.NoError(t, err)
	bitmap, err := gozxing.NewBinaryBitmapFromImage(img)
	require.NoError(t, err)
	code, err := qrcode.NewQRCodeReader().Decode(bitmap, nil)
	require.NoError(t, err)
	scan := body{"eventId": event, "token": code.GetText()}
	call(ticket+"/tickets/use", scan, 200)
	call(ticket+"/tickets/use", scan, 404)
	require.NoError(t, json.Unmarshal(call(listURL, nil, 200), &list))
	require.Equal(t, "USED", list.Tickets[0].Status)
	require.Equal(t, "ISSUED", list.Tickets[1].Status)
	t.Logf("Заказ %s, мероприятие %s. Второй билет доступен по ссылке %s", order, event, qrURL(list.Tickets[1].ID))
}
