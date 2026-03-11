package services

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

type ConfigStruct struct {
	Url    string
	Page   string
	ApiKey string
	Method string
}

type ProcessInterface interface {
	Process(url string, apiKey string, method string) (string, error)
}

type ProcessStruct struct{}

func (p *ProcessStruct) Process(url string, apiKey string, method string) (string, error) {
	req, err := http.NewRequest(method, url, nil)
	if err != nil {
		return "", fmt.Errorf("error creating request: %v", err)
	}

	req.SetBasicAuth(apiKey, "")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return "", fmt.Errorf("error sending request: %v", err)
	}

	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("error status code: %d", resp.StatusCode)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("error reading response: %v", err)
	}

	var data interface{}
	if err := json.Unmarshal(body, &data); err != nil {
		return "", fmt.Errorf("error decoding JSON: %v", err)
	}

	prettyBody, err := json.MarshalIndent(data, "", "  ")
	if err != nil {
		return "", fmt.Errorf("JSON formatting error: %v", err)
	}

	return string(prettyBody), nil
}

type ApplyProcessStruct struct {
	process ProcessInterface
}

func (ap *ApplyProcessStruct) Process(url string, apiKey string, method string) (string, error) {
	return ap.process.Process(url, apiKey, method)
}

// GET/whoami
type AccountInformationInterface interface {
	GetAccountInformation() (string, error)
}

type AccountInformationStruct struct {
	ConfigStruct
}

func (ai *AccountInformationStruct) GetAccountInformation() (string, error) {
	url := ai.Url + "/" + ai.Page
	applyProcess := &ApplyProcessStruct{
		process: &ProcessStruct{},
	}
	return applyProcess.Process(url, ai.ApiKey, ai.Method)
}

type ApplyAccountInformationStruct struct {
	AccountInformation AccountInformationInterface
}

func (aai *ApplyAccountInformationStruct) GetAccountInformation() (string, error) {
	return aai.AccountInformation.GetAccountInformation()
}

// GET/computers
type ComputerInformationInterface interface {
	GetComputerInformation() (string, error)
}

type ComputerInformactionStruct struct {
	ConfigStruct
}

func (ci *ComputerInformactionStruct) GetComputerInformation() (string, error) {
	url := ci.Url + "/" + ci.Page
	applyProcess := &ApplyProcessStruct{
		process: &ProcessStruct{},
	}
	return applyProcess.Process(url, ci.ApiKey, ci.Method)
}

type ApplyComputerInformationStruct struct {
	ComputerInformation ComputerInformationInterface
}

func (aci *ApplyComputerInformationStruct) GetComputerInformation() (string, error) {
	return aci.ComputerInformation.GetComputerInformation()
}

// DELETE/computers
type DeleteComputersInterface interface {
	DeleteComputers() (string, error)
}

type DeleteComputersStruct struct {
	ConfigStruct
}

func (dc *DeleteComputersStruct) DeleteComputers() (string, error) {
	url := dc.Url + "/" + dc.Page
	applyProcess := &ApplyProcessStruct{
		process: &ProcessStruct{},
	}
	return applyProcess.Process(url, dc.ApiKey, dc.Method)
}

type ApplyDeleteComputersStruct struct {
	DeleteComputer DeleteComputersInterface
}

func (dc *ApplyDeleteComputersStruct) DeleteComputers() (string, error) {
	return dc.DeleteComputer.DeleteComputers()
}

// GET/computers/COMPUTER SET
type ComputerSetInterface interface {
	GetComputerSet() (string, error)
}

type ComputerSetStruct struct {
	ConfigStruct
	ComputerSet string
}

func (cs *ComputerSetStruct) GetComputerSet() (string, error) {
	url := cs.Url + "/" + cs.Page + "/" + cs.ComputerSet
	applyProcess := &ApplyProcessStruct{
		process: &ProcessStruct{},
	}
	return applyProcess.Process(url, cs.ApiKey, cs.Method)
}

type ApplyComputerSetStruct struct {
	ComputerSet ComputerSetInterface
}

func (acs *ApplyComputerSetStruct) GetComputerSet() (string, error) {
	return acs.ComputerSet.GetComputerSet()
}

// DELETE/computers/COMPUTER SET
type DeleteComputersSetInterface interface {
	DeleteComputersSet() (string, error)
}

type DeleteComputersSetStruct struct {
	ConfigStruct
	ComputerSet string
}

func (dcs *DeleteComputersSetStruct) DeleteComputersSet() (string, error) {
	url := dcs.Url + "/" + dcs.Page + "/" + dcs.ComputerSet
	applyProcess := &ApplyProcessStruct{
		process: &ProcessStruct{},
	}
	return applyProcess.Process(url, dcs.ApiKey, dcs.Method)
}

type ApplyDeleteComputersSetStruct struct {
	DeleteComputerSet DeleteComputersSetInterface
}

func (adcs *ApplyDeleteComputersSetStruct) DeleteComputersSet() (string, error) {
	return adcs.DeleteComputerSet.DeleteComputersSet()
}

// GET/printers
type GetPrintersInterface interface {
	GetPrinters() (string, error)
}

type GetPrintersStruct struct {
	ConfigStruct
}

func (gp *GetPrintersStruct) GetPrinters() (string, error) {
	url := gp.Url + "/" + gp.Page
	applyProcess := &ApplyProcessStruct{
		process: &ProcessStruct{},
	}
	return applyProcess.Process(url, gp.ApiKey, gp.Method)
}

type ApplyGetPrintersStruct struct {
	GetPrinter GetPrintersInterface
}

func (agp *ApplyGetPrintersStruct) GetPrinters() (string, error) {
	return agp.GetPrinter.GetPrinters()
}

// GET/printers/PRINTER SET
type GetPrintersSetInterface interface {
	GetPrintersSet() (string, error)
}

type GetPrintersSetStruct struct {
	ConfigStruct
	PrinterSet string
}

func (gps *GetPrintersSetStruct) GetPrintersSet() (string, error) {
	url := gps.Url + "/" + gps.Page + "/" + gps.PrinterSet
	applyProcess := &ApplyProcessStruct{
		process: &ProcessStruct{},
	}
	return applyProcess.Process(url, gps.ApiKey, gps.Method)
}

type ApplyGetPrintersSetStruct struct {
	GetPrinterSet GetPrintersSetInterface
}

func (agps *ApplyGetPrintersSetStruct) GetPrintersSet() (string, error) {
	return agps.GetPrinterSet.GetPrintersSet()
}

// GET/computers/COMPUTER SET/printers
type GetComputersSetPrintersInterface interface {
	GetComputersSetPrinters() (string, error)
}

type GetComputersSetPrintersStruct struct {
	ConfigStruct
	ComputerSet string
	Printers    string
}

func (gcsp *GetComputersSetPrintersStruct) GetComputersSetPrinters() (string, error) {
	url := gcsp.Url + "/" + gcsp.Page + "/" + gcsp.ComputerSet + "/" + gcsp.Printers
	applyProcess := &ApplyProcessStruct{
		process: &ProcessStruct{},
	}
	return applyProcess.Process(url, gcsp.ApiKey, gcsp.Method)
}

type ApplyGetComputersSetPrintersStruct struct {
	GetComputerSetPrinters GetComputersSetPrintersInterface
}

func (agcsp *ApplyGetComputersSetPrintersStruct) GetComputersSetPrinters() (string, error) {
	return agcsp.GetComputerSetPrinters.GetComputersSetPrinters()
}

// GET/computers/COMPUTER SET/printers/PRINTER SET
type GetComputersSetPrintersSetInterface interface {
	GetComputerSetPrintersSet() (string, error)
}

type GetComputerSetPrintersSetStruct struct {
	ConfigStruct
	ComputerSet string
	Printers    string
	PrinterSet  string
}

func (gcsps *GetComputerSetPrintersSetStruct) GetComputerSetPrintersSet() (string, error) {
	url := gcsps.Url + "/" + gcsps.Page + "/" + gcsps.ComputerSet + "/" + gcsps.Printers + "/" + gcsps.PrinterSet
	applyProcess := &ApplyProcessStruct{
		process: &ProcessStruct{},
	}
	return applyProcess.Process(url, gcsps.ApiKey, gcsps.Method)
}

type ApplyGetComputerSetPrintersSetStruct struct {
	GetComputersSetPrinterSet GetComputersSetPrintersSetInterface
}

func (agcsps *ApplyGetComputerSetPrintersSetStruct) GetComputerSetPrintersSet() (string, error) {
	return agcsps.GetComputersSetPrinterSet.GetComputerSetPrintersSet()
}

// GET/printjobs
type GetPrintJobsInterface interface {
	GetPrintJobs() (string, error)
}

type GetPrintJobsStruct struct {
	ConfigStruct
}

func (gpj *GetPrintJobsStruct) GetPrintJobs() (string, error) {
	url := gpj.Url + "/" + gpj.Page
	applyProcess := &ApplyProcessStruct{
		process: &ProcessStruct{},
	}
	return applyProcess.Process(url, gpj.ApiKey, gpj.Method)
}

type ApplyGetPrintJobsStruct struct {
	GetPrintJob GetPrintJobsInterface
}

func (agpj *ApplyGetPrintJobsStruct) GetPrintJobs() (string, error) {
	return agpj.GetPrintJob.GetPrintJobs()
}

// DELETE/printjobs
type DeletePrintJobsInterface interface {
	DeletePrintJobs() (string, error)
}

type DeletePrintJobsStruct struct {
	ConfigStruct
}

func (dpj *DeletePrintJobsStruct) DeletePrintJobs() (string, error) {
	url := dpj.Url + "/" + dpj.Page
	applyProcess := &ApplyProcessStruct{
		process: &ProcessStruct{},
	}
	return applyProcess.Process(url, dpj.ApiKey, dpj.Method)
}

type ApplyDeletePrintJobsStruct struct {
	DeletePrintJob DeletePrintJobsInterface
}

func (adpj *ApplyDeletePrintJobsStruct) DeletePrintJobs() (string, error) {
	return adpj.DeletePrintJob.DeletePrintJobs()
}

type PrintJobStruct struct {
	PrinterId   string `json:"printerId"`
	Title       string `json:"title"`
	ContentType string `json:"contentType"`
	Content     string `json:"content"`
	Copies      int    `json:"copies"`
	Source      string `json:"source"`
}

type ProcessWriteInterface interface {
	ProcessWrite(url string, apiKey string, method string, job PrintJobStruct) (string, error)
}

type ProcessWriteStruct struct{}

func (pw *ProcessWriteStruct) ProcessWrite(url string, apiKey string, method string, job PrintJobStruct) (string, error) {
	payloadBytes, err := json.Marshal(job)
	if err != nil {
		return "", fmt.Errorf("error creating JSON: %v", err)
	}

	req, err := http.NewRequest(method, url, bytes.NewBuffer(payloadBytes))
	if err != nil {
		return "", fmt.Errorf("error creating request: %v", err)
	}

	req.SetBasicAuth(apiKey, "")
	req.Header.Set("Content-Type", "application/json")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return "", fmt.Errorf("error sending request: %v", err)
	}

	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusCreated {
		return "", fmt.Errorf("error status code: %d", resp.StatusCode)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("error reading response body: %v", err)
	}

	return string(body), nil
}

type ApplyProcessWriteStruct struct {
	processWrite ProcessWriteInterface
}

func (apw *ApplyProcessWriteStruct) ProcessWrite(url string, apiKey string, method string, job PrintJobStruct) (string, error) {
	return apw.processWrite.ProcessWrite(url, apiKey, method, job)
}

// POST/printjobs
type PostPrintJobsInterface interface {
	PostPrintJobs(job PrintJobStruct) (string, error)
}

type PostPrintJobsStruct struct {
	ConfigStruct
}

func (ppj *PostPrintJobsStruct) PostPrintJobs(job PrintJobStruct) (string, error) {
	url := ppj.Url + "/" + ppj.Page
	PrintJob := &PrintJobStruct{
		PrinterId:   job.PrinterId,
		Title:       job.Title,
		ContentType: job.ContentType,
		Content:     job.Content,
		Copies:      job.Copies,
		Source:      job.Source,
	}

	ApplyProcessWrite := &ApplyProcessWriteStruct{
		processWrite: &ProcessWriteStruct{},
	}

	return ApplyProcessWrite.ProcessWrite(url, ppj.ApiKey, ppj.Method, *PrintJob)
}

type ApplyPostPrintJobsStruct struct {
	PostPrintJob PostPrintJobsInterface
}

func (apj *ApplyPostPrintJobsStruct) PostPrintJobs(job PrintJobStruct) (string, error) {
	return apj.PostPrintJob.PostPrintJobs(job)
}

// GET/printjobs/PRINT JOB SET
type GetPrintJobsSetInterface interface {
	GetPrintJobsSet() (string, error)
}

type GetPrintJobsSetStruct struct {
	ConfigStruct
	PrinteJobSet string
}

func (gpjs GetPrintJobsSetStruct) GetPrintJobsSet() (string, error) {
	url := gpjs.Url + "/" + gpjs.Page + "/" + gpjs.PrinteJobSet
	applyProcess := &ApplyProcessStruct{
		process: &ProcessStruct{},
	}
	return applyProcess.Process(url, gpjs.ApiKey, gpjs.Method)
}

type ApplyGetPrintJobsSetStruct struct {
	GetPrintJobsSeti GetPrintJobsSetInterface
}

func (agpjs *ApplyGetPrintJobsSetStruct) GetPrintJobsSet() (string, error) {
	return agpjs.GetPrintJobsSeti.GetPrintJobsSet()
}

// DELETE/printjobs/PRINT JOB SET
type DeletePrintJobsSetInterface interface {
	DeletePrintJobsSet() (string, error)
}

type DeletePrintJobsSetStruct struct {
	ConfigStruct
	PrintJobSet string
}

func (dpjs *DeletePrintJobsSetStruct) DeletePrintJobsSet() (string, error) {
	url := dpjs.Url + "/" + dpjs.Page + "/" + dpjs.PrintJobSet
	applyProcess := &ApplyProcessStruct{
		process: &ProcessStruct{},
	}
	return applyProcess.Process(url, dpjs.ApiKey, dpjs.Method)
}

type ApplyDeletePrintJobsSetStruct struct {
	DeletePrintJobSet DeletePrintJobsSetInterface
}

func (adpjs *ApplyDeletePrintJobsSetStruct) DeletePrintJobsSet() (string, error) {
	return adpjs.DeletePrintJobSet.DeletePrintJobsSet()
}

// GET/printers/PRINTER SET/printjobs
type GetPrinterSetPrintJobsInterface interface {
	GetPrinterSetPrintJobs() (string, error)
}

type GetPrinterSetPrintJobsStruct struct {
	ConfigStruct
	PrinterSet string
	PrintJobs  string
}

func (gpspj *GetPrinterSetPrintJobsStruct) GetPrinterSetPrintJobs() (string, error) {
	url := gpspj.Url + "/" + gpspj.Page + "/" + gpspj.PrinterSet + "/" + gpspj.PrintJobs
	applyProcess := &ApplyProcessStruct{
		process: &ProcessStruct{},
	}
	return applyProcess.Process(url, gpspj.ApiKey, gpspj.Method)
}

type ApplyGetPrinterSetPrintJobsStruct struct {
	GetPrinterSetPrintJob GetPrinterSetPrintJobsInterface
}

func (agpspj *ApplyGetPrinterSetPrintJobsStruct) GetPrinterSetPrintJobs() (string, error) {
	return agpspj.GetPrinterSetPrintJob.GetPrinterSetPrintJobs()
}

// GET/printers/PRINTER SET/printjobs/PRINT JOB SET
type GetPrinterSetPrinterJobsPrinterJobSetInterface interface {
	GetPrinterSetPrinterJobsPrintJobSet() (string, error)
}

type GetPrinterSetPrinterJobsPrinterJobSetStruct struct {
	ConfigStruct
	PrinterSet  string
	PrintJobs   string
	PrintJobSet string
}

func (gpspjpjs *GetPrinterSetPrinterJobsPrinterJobSetStruct) GetPrinterSetPrinterJobsPrintJobSet() (string, error) {
	url := gpspjpjs.Url + "/" + gpspjpjs.Page + "/" + gpspjpjs.PrinterSet + "/" + gpspjpjs.PrintJobs + "/" + gpspjpjs.PrintJobSet
	applyProcess := &ApplyProcessStruct{
		process: &ProcessStruct{},
	}
	return applyProcess.Process(url, gpspjpjs.ApiKey, gpspjpjs.Method)
}

type ApplyGetPrinterSetPrinterJobsPrinterJobSetStruct struct {
	GetPrinterSetPrinterJobPrintJobSet GetPrinterSetPrinterJobsPrinterJobSetInterface
}

func (agpspjpjs *ApplyGetPrinterSetPrinterJobsPrinterJobSetStruct) GetPrinterSetPrinterJobsPrintJobSet() (string, error) {
	return agpspjpjs.GetPrinterSetPrinterJobPrintJobSet.GetPrinterSetPrinterJobsPrintJobSet()
}

// GET/printjobs/states
type GetPrintJobsStatesInterface interface {
	GetPrintJobsStates() (string, error)
}

type GetPrintJobsStatesStruct struct {
	ConfigStruct
	States string
}

func (gpjs *GetPrintJobsStatesStruct) GetPrintJobsStates() (string, error) {
	url := gpjs.Url + "/" + gpjs.Page + "/" + gpjs.States
	applyProcess := &ApplyProcessStruct{
		process: &ProcessStruct{},
	}
	return applyProcess.Process(url, gpjs.ApiKey, gpjs.Method)
}

type ApplyGetPrintJobsStatesStruct struct {
	GetPrintJobsState GetPrintJobsStatesInterface
}

func (agpjs *ApplyGetPrintJobsStatesStruct) GetPrintJobsStates() (string, error) {
	return agpjs.GetPrintJobsState.GetPrintJobsStates()
}

// GET/printjobs/PRINT JOB SET/states
type GetPrintJobsPrintJobSetStatesInterface interface {
	GetPrintJobsPrintJobSetStates() (string, error)
}

type GetPrintJobsPrintJobSetStatesStruct struct {
	ConfigStruct
	PrintJobSet string
	States      string
}

func (gpjpjss *GetPrintJobsPrintJobSetStatesStruct) GetPrintJobsPrintJobSetStates() (string, error) {
	url := gpjpjss.Url + "/" + gpjpjss.Page + "/" + gpjpjss.PrintJobSet + "/" + gpjpjss.States
	applyProcess := &ApplyProcessStruct{
		process: &ProcessStruct{},
	}
	return applyProcess.Process(url, gpjpjss.ApiKey, gpjpjss.Method)
}

type ApplyGetPrintJobsPrintJobSetStatesStruct struct {
	GetPrintJobsPrintJobSetState GetPrintJobsPrintJobSetStatesInterface
}

func (agpjpjss *ApplyGetPrintJobsPrintJobSetStatesStruct) GetPrintJobsPrintJobSetStates() (string, error) {
	return agpjpjss.GetPrintJobsPrintJobSetState.GetPrintJobsPrintJobSetStates()
}

// GET/computer/COMPUTER ID/scales
type GetComputerComputerIdScalesInterface interface {
	GetComputerComputerIdScales() (string, error)
}

type GetComputerComputerIdScalesStruct struct {
	ConfigStruct
	ComputerId string
	Scales     string
}

func (gccis *GetComputerComputerIdScalesStruct) GetComputerComputerIdScales() (string, error) {
	url := gccis.Url + "/" + gccis.Page + "/" + gccis.ComputerId + "/" + gccis.Scales
	applyProcess := &ApplyProcessStruct{
		process: &ProcessStruct{},
	}
	return applyProcess.Process(url, gccis.ApiKey, gccis.Method)
}

type ApplyGetComputerComputerIdScalesStruct struct {
	GetComputerComputerIdScale GetComputerComputerIdScalesInterface
}

func (agccis *ApplyGetComputerComputerIdScalesStruct) GetComputerComputerIdScales() (string, error) {
	return agccis.GetComputerComputerIdScale.GetComputerComputerIdScales()
}

// GET/computer/COMPUTER ID/scales/DEVICE NAME
type GetComputerComputerIdScalesDeviceNameInterface interface {
	GetComputerComputerIdScalesDeviceName() (string, error)
}

type GetComputerComputerIdScalesDeviceNameStruct struct {
	ConfigStruct
	ComputerId string
	Scales     string
	DeviceName string
}

func (gccisdn *GetComputerComputerIdScalesDeviceNameStruct) GetComputerComputerIdScalesDeviceName() (string, error) {
	url := gccisdn.Url + "/" + gccisdn.Page + "/" + gccisdn.ComputerId + "/" + gccisdn.Scales + "/" + gccisdn.DeviceName
	applyProcess := &ApplyProcessStruct{
		process: &ProcessStruct{},
	}
	return applyProcess.Process(url, gccisdn.ApiKey, gccisdn.Method)
}

type ApplyGetComputerComputerIdScalesDeviceNameStruct struct {
	GetComputerComputerIdScaleDeviceName GetComputerComputerIdScalesDeviceNameInterface
}

func (agccisd *ApplyGetComputerComputerIdScalesDeviceNameStruct) GetComputerComputerIdScalesDeviceName() (string, error) {
	return agccisd.GetComputerComputerIdScaleDeviceName.GetComputerComputerIdScalesDeviceName()
}

// GET/computer/COMPUTER ID/scale/DEVICE NAME/DEVICE NUMBER
type GetComputerComputerIdScaleDeviceNameDeviceNumberInterface interface {
	GetComputerComputerIdScaleDeviceNameDeviceNumbers() (string, error)
}

type GetComputerComputerIdScaleDeviceNameDeviceNumberStruct struct {
	ConfigStruct
	ComputerId   string
	Scale        string
	DeviceName   string
	DeviceNumber string
}

func (gccisdndn *GetComputerComputerIdScaleDeviceNameDeviceNumberStruct) GetComputerComputerIdScaleDeviceNameDeviceNumbers() (string, error) {
	url := gccisdndn.Url + "/" + gccisdndn.Page + "/" + gccisdndn.ComputerId + "/" + gccisdndn.Scale + "/" + gccisdndn.DeviceName + "/" + gccisdndn.DeviceNumber
	applyProcess := &ApplyProcessStruct{
		process: &ProcessStruct{},
	}
	return applyProcess.Process(url, gccisdndn.ApiKey, gccisdndn.Method)
}

type ApplyGetComputerComputerIdScaleDeviceNameDeviceNumberStruct struct {
	GetComputerComputerIdScaleDeviceNameDeviceNumber GetComputerComputerIdScaleDeviceNameDeviceNumberInterface
}

func (agccisdndn *ApplyGetComputerComputerIdScaleDeviceNameDeviceNumberStruct) GetComputerComputerIdScaleDeviceNameDeviceNumbers() (string, error) {
	return agccisdndn.GetComputerComputerIdScaleDeviceNameDeviceNumber.GetComputerComputerIdScaleDeviceNameDeviceNumbers()
}
