package controllers

import (
	"fmt"
	"templates/services"
)

func GetComputers(apiKey string) (string, error) {
	computerInformation := &services.ComputerInformactionStruct{
		ConfigStruct: services.ConfigStruct{
			Url:    "https://api.printnode.com",
			Page:   "computers",
			ApiKey: apiKey,
			Method: "GET",
		},
	}

	applyComputerInformation := &services.ApplyComputerInformationStruct{
		ComputerInformation: computerInformation,
	}

	response, err := applyComputerInformation.GetComputerInformation()
	if err != nil {
		return "", fmt.Errorf("error processing %v", err)
	}

	return string(response), nil
}

func GetComputersComputerSet(apiKey string, computerSet string) (string, error) {
	computerSets := &services.ComputerSetStruct{
		ConfigStruct: services.ConfigStruct{
			Url:    "https://api.printnode.com",
			Page:   "computers",
			ApiKey: apiKey,
			Method: "GET",
		},
		ComputerSet: computerSet,
	}

	applyComputerSet := &services.ApplyComputerSetStruct{
		ComputerSet: computerSets,
	}

	response, err := applyComputerSet.GetComputerSet()
	if err != nil {
		return "", fmt.Errorf("error processing %v", err)
	}

	return string(response), nil
}

func GetPrinters(apiKey string) (string, error) {
	getPrinters := &services.GetPrintersStruct{
		ConfigStruct: services.ConfigStruct{
			Url:    "https://api.printnode.com",
			Page:   "printers",
			ApiKey: apiKey,
			Method: "GET",
		},
	}

	applyGetPrinters := &services.ApplyGetPrintersStruct{
		GetPrinter: getPrinters,
	}

	response, err := applyGetPrinters.GetPrinters()
	if err != nil {
		return "", fmt.Errorf("error processing %v", err)
	}

	return string(response), nil
}

func GetPrintersPrinterSet(apiKey string, printerSet string) (string, error) {
	getPrinterSet := &services.GetPrintersSetStruct{
		ConfigStruct: services.ConfigStruct{
			Url:    "https://api.printnode.com",
			Page:   "printers",
			ApiKey: apiKey,
			Method: "GET",
		},
		PrinterSet: printerSet,
	}

	applyGetPrintersSet := &services.ApplyGetPrintersSetStruct{
		GetPrinterSet: getPrinterSet,
	}

	response, err := applyGetPrintersSet.GetPrintersSet()
	if err != nil {
		return "", fmt.Errorf("error processing %v", err)
	}

	return string(response), nil
}

func GetComputersComputerSetPrinters(apiKey string, computerSet string, printers string) (string, error) {
	getComputersSetPrinters := &services.GetComputersSetPrintersStruct{
		ConfigStruct: services.ConfigStruct{
			Url:    "https://api.printnode.com",
			Page:   "computers",
			ApiKey: apiKey,
			Method: "GET",
		},
		ComputerSet: computerSet,
		Printers:    printers,
	}

	applyGetComputerSetPrinters := &services.ApplyGetComputersSetPrintersStruct{
		GetComputerSetPrinters: getComputersSetPrinters,
	}

	response, err := applyGetComputerSetPrinters.GetComputersSetPrinters()
	if err != nil {
		return "", fmt.Errorf("error processing %v", err)
	}

	return string(response), nil
}

func GetPrintJobs(apiKey string) (string, error) {
	getPrinterJobs := &services.GetPrintJobsStruct{
		ConfigStruct: services.ConfigStruct{
			Url:    "https://api.printnode.com",
			Page:   "printjobs",
			ApiKey: apiKey,
			Method: "GET",
		},
	}

	applyGetPrinterJobs := &services.ApplyGetPrintJobsStruct{
		GetPrintJob: getPrinterJobs,
	}

	response, err := applyGetPrinterJobs.GetPrintJobs()
	if err != nil {
		return "", fmt.Errorf("error processing %v", err)
	}

	return string(response), nil
}

type OptionsStruct struct {
	PrinterId   string
	Title       string
	ContentType string
	Content     string
	Copies      int
	Source      string
}

func PostPrintJobs(apiKey string, option OptionsStruct) (string, error) {
	postPrintJob := &services.PostPrintJobsStruct{
		ConfigStruct: services.ConfigStruct{
			Url:    "https://api.printnode.com",
			Page:   "printjobs",
			ApiKey: apiKey,
			Method: "POST",
		},
	}

	applyPostPrintJob := &services.ApplyPostPrintJobsStruct{
		PostPrintJob: postPrintJob,
	}

	job := services.PrintJobStruct{
		PrinterId:   option.PrinterId,
		Title:       option.Title,
		ContentType: option.ContentType,
		Content:     option.Content,
		Copies:      option.Copies,
		Source:      option.Source,
	}

	response, err := applyPostPrintJob.PostPrintJobs(job)
	if err != nil {
		return "", fmt.Errorf("error processing %v", err)
	}

	return string(response), nil
}

func GetPrintJobsPrintJobSet(apiKey string, printeJobSet string) (string, error) {
	getPrintJobsPrintJobSet := &services.GetPrintJobsSetStruct{
		ConfigStruct: services.ConfigStruct{
			Url:    "https://api.printnode.com",
			Page:   "printjobs",
			ApiKey: apiKey,
			Method: "GET",
		},
		PrinteJobSet: printeJobSet,
	}

	applyGetPrintJobsPrintJobSet := &services.ApplyGetPrintJobsSetStruct{
		GetPrintJobsSeti: getPrintJobsPrintJobSet,
	}

	response, err := applyGetPrintJobsPrintJobSet.GetPrintJobsSet()
	if err != nil {
		return "", fmt.Errorf("error processing %v", err)
	}

	return string(response), nil
}

func GetPrintersPrinterSetPrintJobs(apiKey string, printerSet string, printJobs string) (string, error) {
	getPrinterSetPrintJobs := &services.GetPrinterSetPrintJobsStruct{
		ConfigStruct: services.ConfigStruct{
			Url:    "https://api.printnode.com",
			Page:   "printers",
			ApiKey: apiKey,
			Method: "GET",
		},
		PrinterSet: printerSet,
		PrintJobs:  printJobs,
	}

	applyGetPrinterSetPrintJobs := &services.ApplyGetPrinterSetPrintJobsStruct{
		GetPrinterSetPrintJob: getPrinterSetPrintJobs,
	}

	response, err := applyGetPrinterSetPrintJobs.GetPrinterSetPrintJobs()
	if err != nil {
		return "", fmt.Errorf("error processing %v", err)
	}

	return string(response), nil
}

func GetPrintersPrinterSetPrintJobsPrintJobSet(apiKey string, printerSer string, printJobs string, printJobSet string) (string, error) {
	getPrinterSetPrinterJobsPrintJobSet := &services.GetPrinterSetPrinterJobsPrinterJobSetStruct{
		ConfigStruct: services.ConfigStruct{
			Url:    "https://api.printnode.com",
			Page:   "printers",
			ApiKey: apiKey,
			Method: "GET",
		},
		PrinterSet:  printerSer,
		PrintJobs:   printJobs,
		PrintJobSet: printJobSet,
	}

	applyGetPrinterSetPrinterJobsPrintJobSet := &services.ApplyGetPrinterSetPrinterJobsPrinterJobSetStruct{
		GetPrinterSetPrinterJobPrintJobSet: getPrinterSetPrinterJobsPrintJobSet,
	}

	response, err := applyGetPrinterSetPrinterJobsPrintJobSet.GetPrinterSetPrinterJobsPrintJobSet()
	if err != nil {
		return "", fmt.Errorf("error processing %v", err)
	}

	return string(response), nil
}

func GetPrintJobsStates(apiKey string, states string) (string, error) {
	getPrintJobsStates := &services.GetPrintJobsStatesStruct{
		ConfigStruct: services.ConfigStruct{
			Url:    "https://api.printnode.com",
			Page:   "printjobs",
			ApiKey: apiKey,
			Method: "GET",
		},
		States: states,
	}

	applyGetPrintJobsStates := &services.ApplyGetPrintJobsStatesStruct{
		GetPrintJobsState: getPrintJobsStates,
	}

	response, err := applyGetPrintJobsStates.GetPrintJobsStates()
	if err != nil {
		return "", fmt.Errorf("error processing %v", err)
	}

	return string(response), nil
}

func GetPrintJobsPrintJobSetStates(apiKey string, printJobSet string, states string) (string, error) {
	getPrintJobsPrintJobSetStates := &services.GetPrintJobsPrintJobSetStatesStruct{
		ConfigStruct: services.ConfigStruct{
			Url:    "https://api.printnode.com",
			Page:   "printjobs",
			ApiKey: apiKey,
			Method: "GET",
		},
		PrintJobSet: printJobSet,
		States:      states,
	}

	applyGetPrintJobsPrintJobSetStates := &services.ApplyGetPrintJobsPrintJobSetStatesStruct{
		GetPrintJobsPrintJobSetState: getPrintJobsPrintJobSetStates,
	}

	response, err := applyGetPrintJobsPrintJobSetStates.GetPrintJobsPrintJobSetStates()
	if err != nil {
		return "", fmt.Errorf("error processing %v", err)
	}

	return string(response), nil
}

func GetComputerComputerIdScales(apiKey string, computerId string, scales string) (string, error) {
	getComputerComputerIdScales := &services.GetComputerComputerIdScalesStruct{
		ConfigStruct: services.ConfigStruct{
			Url:    "https://api.printnode.com",
			Page:   "computer",
			ApiKey: apiKey,
			Method: "GET",
		},
		ComputerId: computerId,
		Scales:     scales,
	}

	applyGetComputerComputerIdScales := &services.ApplyGetComputerComputerIdScalesStruct{
		GetComputerComputerIdScale: getComputerComputerIdScales,
	}

	response, err := applyGetComputerComputerIdScales.GetComputerComputerIdScales()
	if err != nil {
		return "", fmt.Errorf("error processing %v", err)
	}

	return string(response), nil
}

func GetComputerComputerIdScalesDeviceName(apiKey string, computerId string, scales string, deviceName string) (string, error) {
	getComputerComputerIdCalesDeviceName := &services.GetComputerComputerIdScalesDeviceNameStruct{
		ConfigStruct: services.ConfigStruct{
			Url:    "https://api.printnode.com",
			Page:   "computer",
			ApiKey: apiKey,
			Method: "GET",
		},
		ComputerId: computerId,
		Scales:     scales,
		DeviceName: deviceName,
	}

	applyGetComputerComputerIdScalesDeviceName := &services.ApplyGetComputerComputerIdScalesDeviceNameStruct{
		GetComputerComputerIdScaleDeviceName: getComputerComputerIdCalesDeviceName,
	}

	response, err := applyGetComputerComputerIdScalesDeviceName.GetComputerComputerIdScalesDeviceName()
	if err != nil {
		return "", fmt.Errorf("error processing %v", err)
	}

	return string(response), nil
}
