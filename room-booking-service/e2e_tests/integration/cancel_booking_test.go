package integration

import (
	"encoding/json"
	"net/http"
	"testing"
)

func TestBookingFlow_CancelBooking_IdempotentAndSlotReturns(t *testing.T) {
	env := setupTestEnv(t)
	client := env.server.Client()

	adminToken := mustDummyLogin(t, client, env.server.URL, "admin")
	userToken := mustDummyLogin(t, client, env.server.URL, "user")

	roomID := mustCreateRoom(t, client, env.server.URL, adminToken)
	mustCreateSchedule(t, client, env.server.URL, adminToken, roomID)

	date := nextDayString()
	slotID := mustGetFirstSlotID(t, client, env.server.URL, userToken, roomID, date)
	bookingID := mustCreateBooking(t, client, env.server.URL, userToken, slotID)

	resp, body := postJSON(t, client, env.server.URL+"/bookings/"+bookingID+"/cancel", userToken, nil)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("cancel booking failed status=%d body=%s", resp.StatusCode, string(body))
	}

	var parsed struct {
		Booking struct {
			ID     string `json:"id"`
			Status string `json:"status"`
		} `json:"booking"`
	}
	if err := json.Unmarshal(body, &parsed); err != nil {
		t.Fatalf("unmarshal cancel booking: %v", err)
	}

	if parsed.Booking.ID != bookingID {
		t.Fatalf("unexpected booking id: %s", parsed.Booking.ID)
	}
	if parsed.Booking.Status != "cancelled" {
		t.Fatalf("unexpected booking status: %s", parsed.Booking.Status)
	}

	resp, body = postJSON(t, client, env.server.URL+"/bookings/"+bookingID+"/cancel", userToken, nil)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("second cancel booking failed status=%d body=%s", resp.StatusCode, string(body))
	}

	if err := json.Unmarshal(body, &parsed); err != nil {
		t.Fatalf("unmarshal second cancel booking: %v", err)
	}
	if parsed.Booking.Status != "cancelled" {
		t.Fatalf("unexpected status after second cancel: %s", parsed.Booking.Status)
	}

	resp, body = getJSON(t, client, env.server.URL+"/rooms/"+roomID+"/slots/list?date="+date, userToken)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("list slots after cancel failed status=%d body=%s", resp.StatusCode, string(body))
	}

	var slotsParsed struct {
		Slots []struct {
			ID string `json:"id"`
		} `json:"slots"`
	}
	if err := json.Unmarshal(body, &slotsParsed); err != nil {
		t.Fatalf("unmarshal slots after cancel: %v", err)
	}

	found := false
	for _, slot := range slotsParsed.Slots {
		if slot.ID == slotID {
			found = true
			break
		}
	}

	if !found {
		t.Fatalf("expected cancelled slot to become available again")
	}
}
