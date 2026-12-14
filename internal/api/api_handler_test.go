package api

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"example.com/crud-example/internal/data"
)

var employeeRepository data.EmployeeRepository
var employee1, employee2 data.Employee

func setupEmployees() {
	employeeRepository.Init()

	employee1 = data.Employee{
		Name:     "Name 1",
		Age:      21,
		Position: "Position 1",
	}
	employeeRepository.SaveEmployee(employee1)

	employee2 = data.Employee{
		Name:     "Name 2",
		Age:      22,
		Position: "Position 2",
	}
	employeeRepository.SaveEmployee(employee2)
}

func assertResponseStatus(t *testing.T, resp http.Response, expectedStatus int) bool {
	if resp.StatusCode != expectedStatus {
		t.Errorf("Expected response status: %v, got: %v", expectedStatus, resp.StatusCode)
		return false
	}
	return true
}

func assertResponseContentType(t *testing.T, resp http.Response, expectedContentType string) bool {
	contentType := resp.Header.Get("Content-Type")
	if contentType != expectedContentType {
		t.Errorf("Expected response Content-Type: %v, got: %v", expectedContentType, contentType)
		return false
	}
	return true
}

func TestMain(m *testing.M) {
	employeeRepository = &data.InMemoryEmployeeRepository{}

	m.Run()
}

func TestGetEmployees(t *testing.T) {
	setupEmployees()

	req := httptest.NewRequest("GET", "/employees", nil)
	w := httptest.NewRecorder()
	handler := NewAPIHandler(employeeRepository)
	handler.ServeHTTP(w, req)

	resp := w.Result()
	if !assertResponseStatus(t, *resp, 200) {
		return
	}
	if !assertResponseContentType(t, *resp, "application/json") {
		return
	}

	var respData []employeeListItem
	err := json.NewDecoder(w.Body).Decode(&respData)
	if err != nil {
		t.Error(err)
		return
	}

	expectedLen := 2
	if len(respData) != expectedLen {
		t.Errorf("Expected %d employees, got %d", expectedLen, len(respData))
		return
	}

	expectedRespData1 := employeeListItem{
		ID:       "1",
		Name:     "Name 1",
		Age:      21,
		Position: "Position 1",
	}
	expectedRespData2 := employeeListItem{
		ID:       "2",
		Name:     "Name 2",
		Age:      22,
		Position: "Position 2",
	}
	if respData[0] != expectedRespData1 {
		t.Errorf("Expected: %v, got: %v", expectedRespData1, respData[0])
		return
	}
	if respData[1] != expectedRespData2 {
		t.Errorf("Expected: %v, got: %v", expectedRespData2, respData[1])
		return
	}
}

func TestGetEmployee1(t *testing.T) {
	setupEmployees()

	req := httptest.NewRequest("GET", "/employees/1", nil)
	w := httptest.NewRecorder()
	handler := NewAPIHandler(employeeRepository)
	handler.ServeHTTP(w, req)

	resp := w.Result()
	if !assertResponseStatus(t, *resp, 200) {
		return
	}
	if !assertResponseContentType(t, *resp, "application/json") {
		return
	}

	var respData employeeResponse
	err := json.NewDecoder(w.Body).Decode(&respData)
	if err != nil {
		t.Error(err)
		return
	}

	expectedRespData := employeeResponse{
		ID:       "1",
		Name:     employee1.Name,
		Age:      employee1.Age,
		Position: employee1.Position,
	}
	if respData != expectedRespData {
		t.Errorf("Expected: %v, got: %v", expectedRespData, respData)
	}
}

func TestGetEmployee2(t *testing.T) {
	setupEmployees()

	req := httptest.NewRequest("GET", "/employees/2", nil)
	w := httptest.NewRecorder()
	handler := NewAPIHandler(employeeRepository)
	handler.ServeHTTP(w, req)

	resp := w.Result()
	if !assertResponseStatus(t, *resp, 200) {
		return
	}
	if !assertResponseContentType(t, *resp, "application/json") {
		return
	}

	var respData employeeResponse
	err := json.NewDecoder(w.Body).Decode(&respData)
	if err != nil {
		t.Error(err)
		return
	}

	expectedRespData := employeeResponse{
		ID:       "2",
		Name:     employee2.Name,
		Age:      employee2.Age,
		Position: employee2.Position,
	}
	if respData != expectedRespData {
		t.Errorf("Expected: %v, got: %v", expectedRespData, respData)
	}
}

func TestPostEmployee(t *testing.T) {
	employeeRepository.Init()

	var reqDataBuf bytes.Buffer
	reqData := createEmployeeRequest{
		Name:     "New Name",
		Age:      30,
		Position: "New Position",
	}
	err := json.NewEncoder(&reqDataBuf).Encode(&reqData)
	if err != nil {
		t.Error(err)
		return
	}

	req := httptest.NewRequest("POST", "/employees", &reqDataBuf)
	w := httptest.NewRecorder()
	handler := NewAPIHandler(employeeRepository)
	handler.ServeHTTP(w, req)

	resp := w.Result()
	if !assertResponseStatus(t, *resp, 200) {
		return
	}
	if !assertResponseContentType(t, *resp, "application/json") {
		return
	}

	var respData employeeResponse
	err = json.NewDecoder(w.Body).Decode(&respData)
	if err != nil {
		t.Error(err)
		return
	}

	expectedRespData := employeeResponse{
		ID:       "1",
		Name:     reqData.Name,
		Age:      reqData.Age,
		Position: reqData.Position,
	}
	if respData != expectedRespData {
		t.Errorf("Expected: %v, got: %v", expectedRespData, respData)
	}
}
