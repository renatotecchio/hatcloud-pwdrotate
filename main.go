package main

import (
	"fmt"
	"log"
	"os/exec"
	"strings"

	"github.com/StackExchange/wmi"
	"golang.org/x/sys/windows/registry"
)

// Win32_ComputerSystemProduct estrutura para UUID da BIOS
type Win32_ComputerSystemProduct struct {
	UUID string
}

// Win32_BIOS estrutura para informações da BIOS
type Win32_BIOS struct {
	SerialNumber string
}

// Win32_DiskDrive estrutura para informações do disco
type Win32_DiskDrive struct {
	SerialNumber string
	Model        string
	MediaType    string
	DeviceID     string
	Index        uint32
}

// Win32_DiskPartition estrutura para partições
type Win32_DiskPartition struct {
	DeviceID  string
	DiskIndex uint32
}

// Win32_LogicalDisk estrutura para volumes lógicos
type Win32_LogicalDisk struct {
	DeviceID  string
	DriveType uint32
}

func getMachineGUID() (string, error) {
	k, err := registry.OpenKey(registry.LOCAL_MACHINE, `SOFTWARE\Microsoft\Cryptography`, registry.QUERY_VALUE)
	if err != nil {
		return "", fmt.Errorf("erro ao abrir chave do registro: %v", err)
	}
	defer k.Close()

	guid, _, err := k.GetStringValue("MachineGuid")
	if err != nil {
		return "", fmt.Errorf("erro ao ler MachineGuid: %v", err)
	}

	return guid, nil
}

func getMachineSID() (string, error) {
	// Executa comando PowerShell para obter o SID da máquina
	cmd := exec.Command("powershell", "-Command",
		"(Get-LocalUser | Select-Object -First 1).SID.AccountDomainSid.Value")
	output, err := cmd.Output()
	if err != nil {
		// Tenta método alternativo usando wmic
		cmd = exec.Command("wmic", "useraccount", "where", "name='%username%'", "get", "sid")
		output, err = cmd.Output()
		if err != nil {
			return "", fmt.Errorf("erro ao obter SID: %v", err)
		}
	}

	// Limpa a saída, removendo linhas extras
	lines := strings.Split(string(output), "\n")
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line != "" && strings.HasPrefix(line, "S-") {
			return line, nil
		}
	}

	return strings.TrimSpace(string(output)), nil
}

func getBIOSUUID() (string, error) {
	var dst []Win32_ComputerSystemProduct
	query := "SELECT UUID FROM Win32_ComputerSystemProduct"
	err := wmi.Query(query, &dst)
	if err != nil {
		return "", fmt.Errorf("erro ao consultar UUID da BIOS: %v", err)
	}

	if len(dst) > 0 {
		return dst[0].UUID, nil
	}

	return "", fmt.Errorf("UUID não encontrado")
}

func getBIOSSerialNumber() (string, error) {
	var dst []Win32_BIOS
	query := "SELECT SerialNumber FROM Win32_BIOS"
	err := wmi.Query(query, &dst)
	if err != nil {
		return "", fmt.Errorf("erro ao consultar Serial Number da BIOS: %v", err)
	}

	if len(dst) > 0 {
		return strings.TrimSpace(dst[0].SerialNumber), nil
	}

	return "", fmt.Errorf("Serial Number da BIOS não encontrado")
}

func getDiskCSerialNumber() (string, error) {
	// Usa PowerShell para obter o serial number do disco físico que contém C:
	cmd := exec.Command("powershell", "-Command",
		`$partition = Get-Partition -DriveLetter C; $disk = Get-Disk -Number $partition.DiskNumber; $disk.SerialNumber`)
	output, err := cmd.Output()
	if err == nil {
		serial := strings.TrimSpace(string(output))
		if serial != "" {
			return serial, nil
		}
	}

	// Método alternativo usando WMI
	// Pega todos os discos físicos
	var disks []Win32_DiskDrive
	query := "SELECT SerialNumber, Model, Index, DeviceID FROM Win32_DiskDrive"
	err = wmi.Query(query, &disks)
	if err != nil {
		return "", fmt.Errorf("erro ao consultar discos: %v", err)
	}

	// Como fallback, retorna o primeiro disco (geralmente é o disco do sistema)
	if len(disks) > 0 {
		serial := strings.TrimSpace(disks[0].SerialNumber)
		if serial != "" {
			return serial, nil
		}
	}

	return "", fmt.Errorf("serial number do disco C: não encontrado")
}

func main() {
	fmt.Println("=================================================")
	fmt.Println("  INFORMAÇÕES DO SISTEMA WINDOWS")
	fmt.Println("=================================================\n")

	// Machine GUID
	fmt.Println("1. Machine GUID (Registry):")
	machineGUID, err := getMachineGUID()
	if err != nil {
		log.Printf("   ERRO: %v\n", err)
	} else {
		fmt.Printf("   %s\n", machineGUID)
	}
	fmt.Println()

	// Machine SID
	fmt.Println("2. SID da Máquina:")
	machineSID, err := getMachineSID()
	if err != nil {
		log.Printf("   ERRO: %v\n", err)
	} else {
		fmt.Printf("   %s\n", machineSID)
	}
	fmt.Println()

	// BIOS UUID
	fmt.Println("3. UUID da BIOS / SMBIOS:")
	biosUUID, err := getBIOSUUID()
	if err != nil {
		log.Printf("   ERRO: %v\n", err)
	} else {
		fmt.Printf("   %s\n", biosUUID)
	}
	fmt.Println()

	// BIOS Serial Number
	fmt.Println("4. Serial Number da BIOS:")
	biosSerial, err := getBIOSSerialNumber()
	if err != nil {
		log.Printf("   ERRO: %v\n", err)
	} else {
		fmt.Printf("   %s\n", biosSerial)
	}
	fmt.Println()

	// Disk Serial Number (C:)
	fmt.Println("5. Serial Number do Disco C:")
	diskSerial, err := getDiskCSerialNumber()
	if err != nil {
		log.Printf("   ERRO: %v\n", err)
	} else {
		fmt.Printf("   %s\n", diskSerial)
	}

	fmt.Println("\n=================================================")
}
