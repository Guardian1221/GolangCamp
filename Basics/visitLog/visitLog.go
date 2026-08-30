package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
	"time"
)

type PatientNotFoundError string

func (p PatientNotFoundError) Error() string {
	return "patient not found"
}

type DoctorNotFoundError string

func (d DoctorNotFoundError) Error() string {
	return "doctor not found"
}

type PatientHistory struct {
	Doctor string
	Date   time.Time
}

type Visits map[string][]PatientHistory

func (v Visits) GetLastVisit(fio, doctor string) (time.Time, error) {
	patientList, inMap := v[fio]

	var errPatient PatientNotFoundError
	var latestDate time.Time

	if !inMap {
		return latestDate, errPatient
	}

	var existDoctor bool

	for _, value := range patientList {
		if value.Doctor != doctor {
			continue
		}

		existDoctor = true

		if value.Date.After(latestDate) {
			latestDate = value.Date
		}
	}

	var errDoctor DoctorNotFoundError

	if !existDoctor {
		return latestDate, errDoctor
	}

	return latestDate, nil
}

func (v Visits) GetHistory(fio string) ([]PatientHistory, error) {
	patientVisits, inMap := v[fio]

	var errorPatient PatientNotFoundError

	if !inMap {
		return patientVisits, errorPatient
	}

	return patientVisits, nil
}

func (v Visits) Save(fio, doctor string, date time.Time) error {
	patientVisit, inMap := v[fio]
	if !inMap {
		v[fio] = []PatientHistory{{doctor, date}}
	} else {
		v[fio] = append(patientVisit, PatientHistory{Doctor: doctor, Date: date})
	}

	return nil
}

func GetHistoryOutput(schedule []PatientHistory) {
	for _, iterator := range schedule {
		fmt.Printf("%s %s\n", iterator.Doctor, iterator.Date.Format("2006-01-02"))
	}
}

func main() {
	patientsHistory := Visits{}
	scanner := bufio.NewScanner(os.Stdin)

	for {
		readWithRetry := func() string {
			for {
				if scanner.Scan() {
					return scanner.Text()
				}
				fmt.Println("Ошибка, попробуйте ещё раз:")
			}
		}

		fmt.Println("Введите команду: (Save, GetHistory или GetLastVisit):")
		command := strings.TrimSpace(readWithRetry())

		var lines []string

		switch command {
		case "Save":
			fmt.Println("Введите ФИО пациента, Специализацию врача - ортопед, Дату - 2020-02-20:")
			lines = make([]string, 3)
			for i := 0; i < 3; i++ {
				lines[i] = strings.TrimSpace(readWithRetry())
			}
			date, err := time.Parse(time.DateOnly, lines[2])

			if err == nil {
				patientsHistory.Save(lines[0], lines[1], date)
			} else {
				fmt.Println("Ошибка, некорректно введена дата")
			}

		case "GetLastVisit":
			fmt.Println("Введите ФИО пациента, Специализацию врача - ортодонт:")
			lines = make([]string, 2)
			for i := 0; i < 2; i++ {
				lines[i] = strings.TrimSpace(readWithRetry())
			}
			date, err := patientsHistory.GetLastVisit(lines[0], lines[1])

			if err == nil {
				fmt.Println(date)
			} else {
				fmt.Println(err)
			}

		case "GetHistory":
			fmt.Println("Введите ФИО пациента:")
			lines = make([]string, 1)
			lines[0] = strings.TrimSpace(readWithRetry())

			schedule, err := patientsHistory.GetHistory(lines[0])

			if err == nil {
				GetHistoryOutput(schedule)
			} else {
				fmt.Println(err)
			}

		default:
			fmt.Println("Неизвестная команда:", command)
		}

	}
}
