package main

import (
	"testing"
	"time"
	"slices"
)

func TestGetLastVisit(t *testing.T){
	const (
		patientName = "Иванов Иван Иванович"
		doctor = "ортопед"
	)

	latestDate, _ := time.Parse(time.DateOnly, "2026-01-30")
	testingDate, _ := time.Parse(time.DateOnly, "2026-01-26")

	t.Run("Correct data", func(t *testing.T){
		patient := Visits{patientName: {PatientHistory{doctor, latestDate}, {doctor, testingDate}}}


		got, _ := patient.GetLastVisit(patientName, doctor)
		want, _ := time.Parse(time.DateOnly, "2026-01-30")

		if got != want {
			t.Errorf("got %q want %q", got, want)
		}	
	})
	
	t.Run("Patient not found", func(t *testing.T){
		var notFound PatientNotFoundError

		patient := Visits{patientName: {PatientHistory{doctor, testingDate}}}

		_, got := patient.GetLastVisit("John Doe", "ортопед")
		
		assertHasError(t, got)

		want := notFound.Error()

		assertError(t, got, want)
	})

	t.Run("Doctor not found", func(t *testing.T){
		var notFound DoctorNotFoundError

		patient := Visits{patientName: {PatientHistory{doctor, testingDate}}}

		_, got := patient.GetLastVisit(patientName, "терапевт")
		
		assertHasError(t, got)

		want := notFound.Error()

		assertError(t, got, want)
	})
}

func TestGetHistory(t * testing.T){
	patient := "Иванов Иван Иванович"
	visitDateOne, _ := time.Parse(time.DateOnly, "2026-03-03")
	visitDateTwo, _ := time.Parse(time.DateOnly, "2026-06-06")

	t.Run("Correct data", func(t *testing.T){
		patients := Visits{patient: {PatientHistory{"терапевт", visitDateOne}, PatientHistory{"ортодонт", visitDateTwo}}}
		
		got, _ := patients.GetHistory(patient)
		want := patients[patient]

		if !slices.Equal(got, want){
			t.Errorf("got %v want %v", got, want)
		}
	})

	t.Run("Patient not found", func(t *testing.T){
		var notFound PatientNotFoundError

		patients := Visits{patient: {PatientHistory{"терапевт", visitDateOne}, PatientHistory{"ортодонт", visitDateTwo}}}
		
		_, got := patients.GetHistory("Кузнецов Александр Михайлович")

		assertHasError(t, got)

		want := notFound.Error()

		assertError(t, got, want)
	})
}

func TestSave(t *testing.T){
	patient := "Иванов Иван Иванович"
	defaultDoctor := "терапевт"
	testingDoctor := "ортодонт"
	defaultPatientVisit, _ := time.Parse(time.DateOnly, "2026-03-03")
	newVisit, _ := time.Parse(time.DateOnly, "2026-06-06")
	
	t.Run("New patient", func(t *testing.T){
		patients := Visits{patient: {PatientHistory{defaultDoctor, defaultPatientVisit}}}
		patientForTest := "Кузнецов Александр Михайлович"
		err := patients.Save(patientForTest, testingDoctor, newVisit)

		var flag bool = false

		for _, j := range patients[patientForTest]{
			if j.Doctor == testingDoctor && time.Time.Equal(j.Date, newVisit) {
				flag = true
				break
			}
		}

		if !flag{
			t.Fatal("Expected patient in map but he didn't")
		}

		assertNotNil(t, err)
	})

	t.Run("New visit", func(t *testing.T){
		patients := Visits{patient: {PatientHistory{defaultDoctor, defaultPatientVisit}}}

		err := patients.Save(patient, testingDoctor, newVisit)

		if len(patients[patient]) < 2 {
			t.Fatal("Expected patients new visit but it didn't")
		}

		assertNotNil(t, err)

	})
}

func assertError(t testing.TB, got error, want string) {
	t.Helper()
	if got.Error() != want {
		t.Errorf("got %v want %v", got, want)
	}
}

func assertHasError(t testing.TB, got error){
	t.Helper()
	if got == nil {
		t.Fatal("expected error but return nil")
	}
}

func assertNotNil(t testing.TB, got error){
	t.Helper()
	if got != nil{
		t.Errorf("got %v want %v", got, nil)
	}
}