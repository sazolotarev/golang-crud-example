package api

import (
	"bytes"
	"encoding/json"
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

func TestMain(m *testing.M) {
	employeeRepository = &data.InMemoryEmployeeRepository{}

	m.Run()
}

func TestGetEmployees(t *testing.T) {
	setupEmployees()

	r := httptest.NewRequest("GET", "/employees", nil)
	w := httptest.NewRecorder()
	handler := NewAPIHandler(employeeRepository)
	handler.ServeHTTP(w, r)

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
	if respData[0].ID != "1" ||
		respData[0].Name != "Name 1" ||
		respData[0].Age != 21 ||
		respData[0].Position != "Position 1" {
		t.Errorf("Mismatch for item 1: %v", respData[0])
		return
	}
	if respData[1].ID != "2" ||
		respData[1].Name != "Name 2" ||
		respData[1].Age != 22 ||
		respData[1].Position != "Position 2" {
		t.Errorf("Mismatch for item 2: %v", respData[1])
		return
	}
}

func TestGetEmployee1(t *testing.T) {
	setupEmployees()

	r := httptest.NewRequest("GET", "/employees/1", nil)
	w := httptest.NewRecorder()
	handler := NewAPIHandler(employeeRepository)
	handler.ServeHTTP(w, r)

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
	if respData.ID != expectedRespData.ID ||
		respData.Name != expectedRespData.Name ||
		respData.Age != expectedRespData.Age ||
		respData.Position != expectedRespData.Position {
		t.Errorf("Expected: %v, got: %v", expectedRespData, respData)
	}
}

func TestGetEmployee2(t *testing.T) {
	setupEmployees()

	r := httptest.NewRequest("GET", "/employees/2", nil)
	w := httptest.NewRecorder()
	handler := NewAPIHandler(employeeRepository)
	handler.ServeHTTP(w, r)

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
	if respData.ID != expectedRespData.ID ||
		respData.Name != expectedRespData.Name ||
		respData.Age != expectedRespData.Age ||
		respData.Position != expectedRespData.Position {
		t.Errorf("Expected: %v, got: %v", expectedRespData, respData)
	}
}

func TestPostEmployee(t *testing.T) {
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

	r := httptest.NewRequest("POST", "/employees", &reqDataBuf)
	w := httptest.NewRecorder()
	handler := NewAPIHandler(employeeRepository)
	handler.ServeHTTP(w, r)

	var respData employeeResponse
	err = json.NewDecoder(w.Body).Decode(&respData)
	if err != nil {
		t.Error(err)
		return
	}

	expectedRespData := employeeResponse{
		ID:       "3",
		Name:     reqData.Name,
		Age:      reqData.Age,
		Position: reqData.Position,
	}
	if respData.ID != expectedRespData.ID ||
		respData.Name != reqData.Name ||
		respData.Age != reqData.Age ||
		respData.Position != reqData.Position {
		t.Errorf("Expected: %v, got: %v", expectedRespData, respData)
	}
}
