# Windows System Information Tool

Aplicação em Go que coleta informações importantes do sistema Windows.

## Informações Coletadas

1. **Machine GUID** - GUID único da máquina do registro do Windows
2. **SID da Máquina** - Security Identifier da máquina
3. **UUID da BIOS/SMBIOS** - Identificador único da BIOS
4. **Serial Number da BIOS** - Número de série da BIOS
5. **Disk Serial Numbers** - Números de série de todos os discos físicos

## Requisitos

- Windows (a aplicação usa APIs específicas do Windows)
- Go 1.21 ou superior
- Permissões de administrador podem ser necessárias para algumas informações

## Como Usar

### 1. Instalar as dependências

```powershell
go mod download
```

### 2. Compilar a aplicação

```powershell
go build -o sysinfo.exe main.go
```

### 3. Executar

```powershell
.\sysinfo.exe
```

Ou execute diretamente sem compilar:

```powershell
go run main.go
```

## Dependências

- `github.com/StackExchange/wmi` - Para consultas WMI (Windows Management Instrumentation)
- `golang.org/x/sys/windows/registry` - Para acesso ao registro do Windows

## Observações

- Algumas informações podem não estar disponíveis em máquinas virtuais
- Execute com privilégios elevados se encontrar erros de permissão
- O SID da máquina pode variar dependendo da configuração do sistema
