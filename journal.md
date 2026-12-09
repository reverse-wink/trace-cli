\# Environment Baseline



\## 2026-12-09



\### 1. Operating System

Command: Get-CimInstance Win32\_OperatingSystem | Select-Object Caption, Version

Output:

Caption                  Version

\-------                  -------

Microsoft Windows 11 Pro 10.0.26300



\### 2. C++ Compiler

Command: g++ --version

Output:

g++.exe (MinGW.org GCC-6.3.0-1) 6.3.0

Copyright (C) 2016 Free Software Foundation, Inc.

This is free software; see the source for copying conditions.  There is NO

warranty; not even for MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE.



\### 3. Available RAM

Command: Get-CimInstance Win32\_OperatingSystem | Select-Object @{Name="Total RAM (GB)";Expression={\[math]::Round($\_.TotalVisibleMemorySize/1MB,2)}}, @{Name="Available RAM (GB)";Expression={\[math]::Round($\_.FreePhysicalMemory/1MB,2)}}

Output:

Total RAM (GB) Available RAM (GB)

\-------------- ------------------

&#x20;         7.73               0.84



\### 4. Free Disk Space

Command: Get-PSDrive -Name (Get-Location).Drive.Name

Output:

Name           Used (GB)     Free (GB) Provider      Root                                               CurrentLocation

\----           ---------     --------- --------      ----                                               ---------------

C                 212.75         18.19 FileSystem    C:\\                                         Users\\lenovo\\trace-cli

