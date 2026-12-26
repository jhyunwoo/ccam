---
title: "ติดตั้ง ccam"
metaTitle: "ติดตั้ง ccam บน Linux, macOS และ Windows"
description: "ติดตั้ง ccam บน Linux, macOS หรือ Windows ด้วยคำสั่งเดียว Homebrew ไฟล์ .deb หรือ go install แล้วอัปเดตด้วย ccam update โดยต้องติดตั้ง Claude Code ไว้ก่อน"
updated: 2026-12-27
order: 1
translation: machine
sourceHash: "fb3980110aab"
---

ccam เป็นตัวเปิด Claude Code ให้คุณ จึงต้องติดตั้ง [Claude Code](https://docs.claude.com/en/docs/claude-code/overview) ก่อน แล้วลองรัน `claude --version` ให้แน่ใจว่าใช้งานได้

บน Linux หรือ macOS ให้รันคำสั่งนี้ในเทอร์มินัล:

```sh
curl -fsSL https://ccam.dev/install.sh | sh
```

สคริปต์จะดาวน์โหลดรุ่นที่ตรงกับระบบของคุณ ตรวจ checksum แบบ SHA-256 แล้ววาง `ccam` ไว้ใน `~/.local/bin` ซึ่งเป็นโฟลเดอร์เดียวกับที่ ccam จะสร้างคำสั่งลัดที่คุณเลือกในภายหลัง เช่น `ccwork` ถ้าโฟลเดอร์นี้ยังไม่อยู่ใน `PATH` สคริปต์จะพิมพ์บรรทัดที่ต้องเพิ่มลงใน `~/.bashrc` หรือ `~/.zshrc` ให้

บน Windows ให้รันคำสั่งนี้ใน PowerShell:

```powershell
irm https://ccam.dev/install.ps1 | iex
```

สคริปต์จะดาวน์โหลด `ccam_windows_<arch>.zip` ตรวจ checksum แบบ SHA-256 แล้ววาง `ccam.exe` ไว้ใน `%USERPROFILE%\.local\bin` ซึ่งเป็นโฟลเดอร์ที่ตัวติดตั้งของ Claude Code ใช้วาง `claude.exe` ถ้าโฟลเดอร์นี้ยังไม่อยู่ใน `PATH` ของผู้ใช้ สคริปต์จะเพิ่มให้โดยไม่แตะรายการเดิมอย่าง `%USERPROFILE%\bin` เสร็จแล้วให้เปิดเทอร์มินัลใหม่

## ระบบที่รองรับ

- Linux บน x86-64 และ ARM64: Ubuntu, Debian, Fedora, Arch, Alpine และดิสทริบิวชันอื่น ๆ ไบนารีเป็นแบบ static จึงไม่ต้องติดตั้งไลบรารีอื่นเพิ่ม
- macOS บน Apple silicon และ Intel
- Windows 10 และ 11 บน x86-64 และ ARM64 ใช้ได้ทั้งใน PowerShell, Windows Terminal และ Git Bash:
  - โฟลเดอร์ที่ใช้ร่วมกันทำงานได้โดยไม่ต้องเปิด Developer Mode
  - ไฟล์ที่ใช้ร่วมกัน (`settings.json`, `CLAUDE.md`, `history.jsonl`) ต้องเปิด Developer Mode (Settings > System > For developers) เพราะ Windows ยอมให้สร้างลิงก์ไปยังไฟล์ได้เฉพาะในโหมดนี้หรือเมื่อเป็นผู้ดูแลระบบ ดู[การใช้ร่วมกันบน Windows](/features/share#on-windows)
  - ถ้าไม่ได้เปิด Developer Mode คำสั่ง `ccam add` ครั้งแรกจะสร้างกลุ่ม `default` ที่ใช้ร่วมกันแค่เซิร์ฟเวอร์ MCP กับส่วนขยาย แล้วบอกวิธีเพิ่มส่วนที่เหลือหลังเปิด Developer Mode
- ใน WSL ก็ใช้ ccam ได้เหมือนบน Linux ระบบอื่น

## วิธีติดตั้งแบบอื่น

**Homebrew** บน macOS และ Linux:

```sh
brew install jhyunwoo/tap/ccam
```

ccam ยังคงสร้างคำสั่งลัดอย่าง `ccwork` ไว้ใน `~/.local/bin` โฟลเดอร์นี้จึงต้องอยู่ใน `PATH` ของคุณ และคำสั่งลัดยังใช้ได้ตามเดิมหลังรัน `brew upgrade`

**แพ็กเกจสำหรับ Debian และ Ubuntu** ดาวน์โหลด `ccam_<version>_linux_amd64.deb` จาก[หน้า Releases](https://github.com/jhyunwoo/ccam/releases) แล้วติดตั้ง:

```sh
sudo apt install ./ccam_*_linux_amd64.deb
```

แพ็กเกจนี้ติดตั้ง ccam ไว้ที่ `/usr/bin/ccam`

**จากซอร์สโค้ด** ใช้ Go 1.26 ขึ้นไป:

```sh
go install github.com/jhyunwoo/ccam/cmd/ccam@latest
```

ถ้าติดตั้งจากแท็กของรุ่น (`@latest` หรือ `@vX.Y.Z`) ccam จะแสดงเวอร์ชันนั้น และทั้ง `ccam update` กับการเสนออัปเดตในแดชบอร์ดจะใช้ได้ตามปกติ แต่ถ้าบิลด์จาก `@main` หรือจากโค้ดในเครื่องที่มีคอมมิตต่อจากแท็ก เวอร์ชันจะแสดงเป็น `dev` และ `ccam update` จะไม่ยอมอัปเดต เว้นแต่จะใส่ `--version`

**ติดตั้งเวอร์ชันที่ต้องการ** ตั้งค่า `CCAM_VERSION`:

```sh
curl -fsSL https://ccam.dev/install.sh | CCAM_VERSION=v0.1.0 sh
```

```powershell
$env:CCAM_VERSION = 'v0.1.0'; irm https://ccam.dev/install.ps1 | iex
```

## การเติมคำอัตโนมัติในเชลล์

```sh
ccam completion bash > ~/.local/share/bash-completion/completions/ccam
ccam completion zsh > "${fpath[1]}/_ccam"
ccam completion fish > ~/.config/fish/completions/ccam.fish
```

```powershell
ccam completion powershell >> $PROFILE
```

การเติมคำอัตโนมัติครอบคลุมทุกคำสั่งและตัวเลือกของ `ccam` รวมถึงชื่อบัญชีด้วย

## ปลั๊กอินสำหรับ Claude Code

ติดตั้งปลั๊กอิน ccam ไว้เพื่อให้ใช้ ccam ได้เต็มที่ เพราะทั้งการแจ้งเตือนและบันทึกขีดจำกัดเมื่อถึงขีดจำกัดการใช้งาน คำสั่ง `/ccam:switch` [การสลับบัญชีอัตโนมัติ](/features/auto-switch) และการที่ Claude เรียกใช้ [`ccam agent`](/features/agent) ล้วนต้องอาศัยปลั๊กอินนี้ ปลั๊กอินยังสอนให้ Claude Code ใช้ ccam เองได้ด้วย เช่น ดูว่าบัญชีไหนยังเหลือโควตา เริ่ม worker `claude -p` หลายตัวพร้อมกันโดยให้แต่ละตัวใช้คนละบัญชีด้วย `ccam pick` และใช้ `ccam ext` อธิบายว่าทำไม skill หรือเซิร์ฟเวอร์ MCP บางตัวถึงหายไป ติดตั้งจากภายใน Claude Code:

```text
/plugin install ccam --marketplace jhyunwoo/ccam
```

ปลั๊กอินนี้เพิ่มสิ่งต่อไปนี้:

- skill ที่แนะนำคำสั่งสำหรับเข้าสู่ระบบหรือย้ายไฟล์ แต่ไม่รันคำสั่งเหล่านั้นเอง
- คำสั่ง `/ccam:usage`, `/ccam:ext` และ `/ccam:switch`
- skill `/ccam:agent-driven-development` ซึ่งรันงานแต่ละงานของแผนและการรีวิวผ่าน [`ccam agent`](/features/agent#running-a-whole-plan-on-other-accounts) การใช้งานของแผนจึงไปตกที่บัญชีอื่นของคุณ (ถ้ามีปลั๊กอินอยู่แล้ว ให้[อัปเดต](/docs/skills#3-update-or-remove))
- hook สองตัว ([รายละเอียด](/features/next#inside-claude-code)) ตัวแรกแสดงการแจ้งเตือนในเทอร์มินัลเมื่อเซสชันหยุดเพราะถึงขีดจำกัดการใช้งาน และบน Linux กับ macOS ถ้าเปิด [`auto_switch`](/features/auto-switch) ไว้ ccam จะย้ายเซสชันไปยังบัญชีอื่นที่ยังเหลือโควตาต่อให้ ส่วนอีกตัวทำให้ `/ccam:switch [account]` ส่งต่อการสนทนาไปยังบัญชีอื่นได้

hook เหล่านี้เรียก `ccam` จึงต้องมี ccam อยู่ใน `PATH` ที่ Claude Code มองเห็น ติดตั้งปลั๊กอินครั้งเดียวก็พอ เพราะทุกบัญชีที่ใช้ส่วนขยายและ `settings.json` ร่วมกันผ่านกลุ่ม (อย่างที่กลุ่ม `default` ทำ) จะโหลดปลั๊กอินนี้ทั้งหมด ดูได้ด้วย `ccam ext` ว่าบัญชีไหนโหลดปลั๊กอินแล้วบ้าง

[Skills และปลั๊กอิน](/docs/skills)อธิบาย skill และคำสั่งแต่ละตัวว่าทำอะไร ใช้เมื่อไร และต้องพูดอะไรกับ Claude

## แผงเอเจนต์

ปลั๊กอิน `ccam-agents` เพิ่มแผงข้างการสนทนา แสดงว่าใครกำลังทำงานให้เซสชันนี้ เป็นต้นไม้ต้นเดียวเรียงตามลำดับที่การรันเริ่ม บรรทัดแรกคือเซสชันหลัก พร้อมบัญชีของเซสชันเมื่อมีการรัน [`ccam agent`](/features/agent#watching-agents) ที่ระบุบัญชีนั้น กับ `working` หรือ `idle` และจำนวนการรันแยกตามสถานะ ใต้บรรทัดนั้นคือการรัน `ccam agent` ที่เซสชันนี้เริ่มไว้ และ subagent ของ Claude Code เอง (เครื่องมือ Agent) โดยแต่ละแถวมีสถานะ (ตัวหมุนขณะที่กำลังรัน จากนั้นเป็น `✓` เสร็จ `✗` ล้มเหลว `■` หยุด) บัญชีสำหรับเอเจนต์ของ ccam เวลาที่รันมาแล้ว และงานที่ได้รับ การรันที่ไปต่อจากการรันอื่น ไม่ว่าจะเป็นด้วยบัญชีอื่นเมื่อถึงขีดจำกัดการใช้งานหรือผ่าน `--resume` จะอยู่ใต้การรันที่มันไปต่อ การรันที่ไปต่อเมื่อถึงขีดจำกัดจะแสดง `↪` และการรันที่ไปต่อนั้นมีชื่อว่า `after limit` พร้อมบัญชีใหม่ ส่วนการรันที่เกิดจาก resume จะมีเครื่องหมาย `↻` ถ้าแผงกว้างพอ แต่ละแถวจะมีแถบเวลาบนแกนเดียวกันด้วย เมื่อมีการรันที่จบแล้วมากกว่าจำนวนแถว การรันที่เก่าที่สุดจะถูกพับรวมเป็น `… <n> earlier finished` แถบสถานะจะแสดง `ccam: <n> agent(s) running` ตราบใดที่ยังมีการรันของทั้งสองแบบอยู่ ติดตั้งจากภายใน Claude Code:

```text
/plugin install ccam-agents --marketplace jhyunwoo/ccam
```

ต้องใช้ Claude Code เวอร์ชันที่รัน mod ได้ (ทดสอบกับ 2.1.336) และต้องมี `ccam` อยู่ใน `PATH` ถ้า ccam เก่าเกินไป แผงจะแสดง `This needs a newer ccam: run ccam update.` และถ้าไม่มี `ccam` ใน `PATH` จะแสดง `ccam was not found on the PATH.` แผงจะเปิดเองครั้งเดียว เมื่อการรันแบบใดแบบหนึ่งของเซสชันนี้เริ่มเป็นครั้งแรก และเฉพาะเมื่อเทอร์มินัลกว้างอย่างน้อย 144 คอลัมน์ ส่วน `/ccam-agents` เปิดแผงได้ทุกความกว้าง แผงแสดงเฉพาะการรันของเซสชันนี้ เอเจนต์ของเซสชันที่ย้ายไปอยู่ในโปรเซสอื่นจะไม่แสดง อย่างที่ [`auto_switch`](/features/auto-switch) และการส่งต่อ (relay) ทำ และไม่แสดง teammate หรือเอเจนต์ของ workflow เช่นกัน แถวของ subagent ใน Claude Code อยู่ได้นานเท่ากับโปรเซส Claude Code ดังนั้น `/clear` จะไม่ทำให้แถวหายไป แต่แถวจะหายไปเมื่อเริ่ม Claude Code ใหม่

## ตรวจสอบการติดตั้ง

```sh
ccam version
ccam doctor
```

`ccam doctor` ตรวจว่าหา Claude Code เจอ และโฟลเดอร์บัญชี ลิงก์ และการเข้าสู่ระบบทุกรายการเรียบร้อยดี จากนั้นทำต่อที่[การตั้งค่าครั้งแรก](/docs/quick-start)

## อัปเดต

```sh
ccam update --check
ccam update
```

`ccam update --check` แค่บอกว่ามีรุ่นที่ใหม่กว่าหรือไม่ ส่วน `ccam update` จะดาวน์โหลดรุ่นสำหรับระบบของคุณ เทียบ checksum แบบ SHA-256 กับ `checksums.txt` ของรุ่นนั้น แล้วแทนที่ไฟล์ `ccam` ในขั้นตอนเดียว ถ้า checksum ไม่ตรงกันจะไม่มีอะไรเปลี่ยนเลย คำสั่งลัดอย่าง `ccwork` เป็นลิงก์ไปยัง ccam จึงใช้เวอร์ชันใหม่ได้ทันที

```console
$ ccam update --check
ccam 0.3.0 is available (you have 0.2.0). Run `ccam update`.
$ ccam update
→ downloading https://github.com/jhyunwoo/ccam/releases/download/v0.3.0/ccam_linux_amd64.tar.gz
✓ Updated ccam 0.2.0 → 0.3.0 (/home/me/.local/bin/ccam)
$ ccam update
ccam 0.3.0 is up to date.
```

แดชบอร์ด (`ccam` แบบไม่ใส่อาร์กิวเมนต์ในเทอร์มินัล) ก็ตรวจหารุ่นใหม่ทุกครั้งที่เปิดเช่นกัน ถ้ามีจะเสนอให้อัปเดต: กด `U` แล้วยืนยัน นอกจากแดชบอร์ดแล้วไม่มีคำสั่งไหนตรวจหาอัปเดต และ ccam จะไม่อัปเดตเองโดยไม่ถามก่อน หากต้องการติดตั้งรุ่นใดรุ่นหนึ่ง รวมถึงรุ่นที่เก่ากว่า ให้ใส่ `--version` ส่วน `ccam --dry-run update` จะแสดงว่าจะดาวน์โหลดและแทนที่อะไรบ้างโดยไม่เปลี่ยนแปลงอะไรจริง

```sh
ccam update --version v0.2.0
ccam --dry-run update
```

การรันสคริปต์ติดตั้งซ้ำก็อัปเดตตัวที่อยู่ใน `~/.local/bin` ได้เหมือนกัน ถ้าคุณบิลด์ ccam ด้วย `go install` จากแท็กของรุ่น จะใช้ `ccam update` หรือรันคำสั่ง `go install` เดิมอีกครั้งก็ได้

**Windows** `ccam update` จะดาวน์โหลดไฟล์ `.zip` สำหรับ Windows และเนื่องจาก Windows ไม่ยอมให้แทนที่โปรแกรมที่กำลังทำงานอยู่ ccam จึงเปลี่ยนชื่อไบนารีเดิมเป็น `ccam.exe.old` ซึ่งการอัปเดตครั้งถัดไปจะลบทิ้ง แต่ถ้ายังมีเซสชันที่รันจาก `ccam.exe.old` ตัวก่อนหน้าอยู่ ชื่อจะเป็น `ccam.exe.old-<time>` แทน จากนั้น ccam จะสร้างคำสั่งลัดที่เป็นฮาร์ดลิงก์ใหม่ทันที การรัน `install.ps1` ซ้ำก็ทำงานแบบเดียวกัน แม้จะยังมีเซสชัน Claude Code ที่รันจากไบนารีเดิมอยู่ และเมื่อสร้างคำสั่งลัดที่เป็นฮาร์ดลิงก์ใหม่แล้ว สคริปต์จะพิมพ์ `OK 2 shortcuts now run the new ccam`

**Homebrew** ถ้าติดตั้ง ccam ผ่าน Homebrew `ccam update` จะปล่อยให้ Homebrew เป็นผู้อัปเดต ให้อัปเดตด้วยคำสั่งนี้:

```sh
brew upgrade ccam
```

**แพ็กเกจสำหรับ Debian และ Ubuntu** `ccam update` จะไม่แทนที่ `/usr/bin/ccam` ที่ติดตั้งผ่าน apt แต่จะพิมพ์ขั้นตอนต่อไปนี้ให้แทน: ดาวน์โหลด `ccam_<version>_linux_amd64.deb` ตัวใหม่จาก[หน้า Releases](https://github.com/jhyunwoo/ccam/releases) แล้วติดตั้งทับตัวเดิม:

```sh
sudo apt install ./ccam_*_linux_amd64.deb
```

## ถอนการติดตั้ง

`ccam uninstall` จะลบ ccam และทุกอย่างที่ ccam สร้างขึ้น โดยแสดงรายการสิ่งที่จะลบให้ดูก่อน แล้วจึงถามยืนยัน:

```sh
ccam --dry-run uninstall
ccam uninstall
```

`ccam --dry-run uninstall` แสดงแค่รายการนั้นโดยไม่ลบอะไร ถ้ารันโดยไม่มีตัวเลือกนี้ `ccam uninstall` จะทำดังนี้:

- ลบทุกบัญชีแบบเดียวกับ `ccam remove` บัญชีที่อยู่ในโฟลเดอร์ของ ccam จะออกจากระบบก่อน แล้วจึงลบทิ้งทั้งโฟลเดอร์ รวมทั้งประวัติการสนทนาและการตั้งค่าของบัญชีนั้นด้วย
- โฟลเดอร์ `~/.claude` ที่คุณ[นำเข้า](/docs/commands)ไว้จะยังอยู่ที่เดิม เพื่อให้ `claude` แบบปกติใช้ต่อได้ ถ้าโฟลเดอร์นี้อยู่ในกลุ่ม จะได้สำเนาของทุกอย่างที่เคยใช้ร่วมกันกลับคืนมา ccam จะเอาแถบสถานะของตัวเองออกจาก `settings.json` ของโฟลเดอร์ แล้วคืนแถบสถานะเดิมที่ ccam ครอบไว้ (ถ้ามี) และถ้าโฟลเดอร์มีปลั๊กอิน ccam อยู่ ccam จะพิมพ์คำสั่ง `/plugin uninstall` ไว้ให้รันใน Claude Code
- ลบคำสั่งลัดทั้งหมด รวมทั้ง `~/.config/ccam`, `~/.local/share/ccam` (รวมถังขยะของ ccam) และ `~/.local/state/ccam` แล้วจึงลบคำสั่ง `ccam` เองเป็นอย่างสุดท้าย

ถ้ามีบัญชีใดกำลังทำงานอยู่ ccam จะไม่ยอมถอนการติดตั้ง ให้ปิดเซสชัน Claude Code ของบัญชีนั้นก่อน ส่วน `/usr/bin/ccam` ที่ติดตั้งผ่าน apt จะยังอยู่ ให้ลบทีหลังด้วย `sudo apt remove ccam` ตัวที่ติดตั้งผ่าน Homebrew ก็ยังอยู่เช่นกัน ให้ลบด้วย `brew uninstall ccam` และบน Windows โปรแกรมที่กำลังทำงานลบตัวเองไม่ได้ `ccam uninstall` จึงจบด้วยการพิมพ์คำสั่ง `Remove-Item` สำหรับลบ `ccam.exe`
