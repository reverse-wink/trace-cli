# Environment Baseline

## Date: 2026-12-09

### 1. Operating System

**Command:**
```powershell
Get-CimInstance Win32_OperatingSystem | Select-Object Caption, Version
```

**Output:**
```text
Caption                  Version
-------                  -------
Microsoft Windows 11 Pro 10.0.26300
```

### 2. C++ Compiler

**Command:**
```powershell
g++ --version
```

**Output:**
```text
g++.exe (MinGW.org GCC-6.3.0-1) 6.3.0
```

### 3. Available RAM

**Command:**
```powershell
Get-CimInstance Win32_OperatingSystem | Select-Object @{Name="Total RAM (GB)";Expression={[math]::Round($_.TotalVisibleMemorySize/1MB,2)}}, @{Name="Available RAM (GB)";Expression={[math]::Round($_.FreePhysicalMemory/1MB,2)}}
```

**Output:**
```text
Total RAM (GB) Available RAM (GB)
-------------- ------------------
7.73           0.84
```

### 4. Free Disk Space

**Command:**
```powershell
Get-PSDrive -Name (Get-Location).Drive.Name
```

**Output:**
```text
Name Used (GB) Free (GB) Provider
C    212.75    18.19     FileSystem
```
