---
title: "การสลับบัญชี"
description: "เปิด Claude Code ในชื่อบัญชีใดก็ได้ด้วย ccam <name> หมายเลขบัญชี คำสั่งลัดอย่าง ccwork หรือแดชบอร์ด อาร์กิวเมนต์ที่ตามมาจะส่งให้ claude โดยไม่เปลี่ยนแปลง"
updated: 2026-12-23
order: 2
translation: machine
sourceHash: "014dfbe79986"
---

การสลับบัญชีก็คือการเปิด Claude Code ในชื่อบัญชีที่ต้องการ ซึ่งทำได้หลายทาง เช่น `ccam work`, `ccam 2` คำสั่งลัดอย่าง `ccwork` หรือแดชบอร์ด ทุกอย่างที่อยู่หลังชื่อบัญชีจะส่งต่อให้ `claude` โดยไม่เปลี่ยนแปลง จึงใช้แทน `claude` ได้ทุกที่ ทั้งในเทอร์มินัล ในสคริปต์ หรือเมื่อส่งอินพุตเข้ามาทางไปป์ เซสชันจะอยู่ในบัญชีเดิมจนกว่าจะจบ ถ้าต้องการพาการสนทนาไปต่อในบัญชีอื่น ดู[ทำงานต่อเมื่อถึงขีดจำกัด](/features/next)

## วิธีใช้

### เปิดบัญชี

```sh
ccam work
ccam 2
ccam run work
```

`ccam work` เปิด Claude Code ในชื่อบัญชี `work` ส่วน `ccam 2` เปิดบัญชีหมายเลข 2 ใน `ccam list` คำสั่ง `ccam run work` เป็นรูปเต็มของ `ccam work` และ `ccam run` ที่ไม่ระบุชื่อจะเปิดบัญชีของโฟลเดอร์หรือบัญชีเริ่มต้น ([ดูด้านล่าง](#without-an-account-name)) ชื่อบัญชีต้องไม่ซ้ำกับชื่อคำสั่งของ ccam เช่น `add`, `list`, `run` หรือ `usage` คำสั่ง `ccam <word>` จึงไม่มีวันกำกวม

### ส่งอาร์กิวเมนต์ให้ Claude Code

```sh
ccam work --resume
ccam work -p "fix the tests" --output-format json
cat log.txt | ccam work -p "find the cause"
```

ccam ไม่อ่านอาร์กิวเมนต์ที่อยู่หลังชื่อบัญชี แต่ส่งต่อให้ `claude` ตามลำดับเดิม `ccam work --resume` จึงรัน `claude --resume` ในชื่อ `work` และ `ccam work --help` แสดงข้อความช่วยเหลือของ Claude Code ส่วน `--` หลังชื่อบัญชีจะใส่หรือไม่ก็ได้ อินพุตมาตรฐาน รหัสออก และสัญญาณทำงานเหมือนกับ `claude` ทุกอย่าง คุณจึงส่งอินพุตเข้าทางไปป์และรันจากสคริปต์ได้

ccam อ่านตัวเลือกของตัวเองเฉพาะที่อยู่ก่อนชื่อบัญชีเท่านั้น ได้แก่ `--dry-run` กับ `--fallback` (ดูด้านล่าง), `--no-auto-switch` ([ให้เซสชันอยู่กับบัญชีเดิม](/features/auto-switch#keep-one-session-on-its-account)เมื่อเปิด `auto_switch` อยู่), `-v` หรือ `--version` ที่เป็นอาร์กิวเมนต์แรก (พิมพ์ `ccam <version>`) และ `-h` หรือ `--help` (แสดงข้อความช่วยเหลือของ ccam เมื่อใช้แบบ `ccam --help` หรือ `ccam run --help`) ส่วนอาร์กิวเมนต์ทุกตัวหลังชื่อบัญชีเป็นของ Claude Code รวมถึง `--dry-run` และ `--help` ด้วย

### คำสั่งลัด

คำสั่งลัดคือคำสั่งเฉพาะของบัญชีหนึ่ง เช่น `ccwork` สำหรับ `work` คำสั่ง `ccam add` จะเสนอให้สร้างตอนเพิ่มบัญชี และเพิ่มทีหลังได้ด้วย `ccam shortcut`:

```console
$ ccam shortcut work ccwork
✓ shortcut for work: ccwork
```

จากนั้น `ccwork --resume` จะทำงานเหมือน `ccam work --resume` ทุกประการ ส่วนการเปลี่ยนชื่อ การลบ และการใช้บน Windows อธิบายไว้ใน[คำสั่งลัด](/features/shortcuts)

### แดชบอร์ด

ถ้ารัน `ccam` โดยไม่มีอาร์กิวเมนต์ และอินพุตกับเอาต์พุตมาตรฐานเป็นเทอร์มินัล จะเปิด[แดชบอร์ด](/features/dashboard) ถ้าไม่ใช่เทอร์มินัลจะพิมพ์ `ccam list` แทน ในแดชบอร์ดให้เลื่อนไปที่บัญชี (ด้วยปุ่มลูกศร หรือพิมพ์หมายเลขบัญชี) แล้วกด `Enter` เพื่อเปิด ปุ่ม `n` เปิดบัญชีที่เหลือโควตามากที่สุด และ `o` ให้เลือก `--continue`, `--resume` หรืออาร์กิวเมนต์อื่น แดชบอร์ดจะปิดตัวก่อนที่ Claude Code จะเริ่ม เทอร์มินัลจึงกลับสู่สภาพปกติก่อน

### ไม่ระบุชื่อบัญชี

```sh
ccam -p "summarise"
ccam use work
ccam folder work ~/code/company
```

ถ้าอาร์กิวเมนต์แรกขึ้นต้นด้วย `-` และไม่ใช่แฟล็กของ ccam เอง ccam จะเลือกบัญชีให้และส่งอาร์กิวเมนต์ทั้งหมดให้ Claude Code บัญชีที่เลือกคือบัญชีที่ตั้งไว้สำหรับโฟลเดอร์ปัจจุบันด้วย [`ccam folder`](/features/folder) ถ้าไม่มีก็ใช้บัญชีเริ่มต้น คือบัญชีที่ตั้งด้วย `ccam use` หรือบัญชีที่หมายเลขน้อยที่สุดถ้ายังไม่ได้ตั้ง ([รายละเอียด](/docs/account-selection#starting-without-an-account-name))

`ccam use work` ตั้ง `work` เป็นบัญชีเริ่มต้น ส่วน `ccam folder work ~/code/company` ตั้ง `work` เป็นบัญชีของโฟลเดอร์นั้นและทุกโฟลเดอร์ย่อย ไม่ว่าบัญชีเริ่มต้นจะเป็นบัญชีไหน

### ดูก่อนเปิดจริง

```sh
ccam --dry-run work -p "fix the tests"
```

`--dry-run` พิมพ์คำสั่งที่ ccam จะรันแล้วจบการทำงาน โดยไม่เปิด Claude Code ใช้ได้ทั้งแบบ `ccam --dry-run work`, `ccam run --dry-run work` และ `ccam --dry-run` (สำหรับบัญชีของโฟลเดอร์หรือบัญชีเริ่มต้น) และจะใส่ `--dry-run` กับ `--fallback` สลับลำดับกันก็ได้

การทดลองรัน (dry run) จะพิมพ์บรรทัดเดียวที่นำไปวางในเชลล์ หรือใน PowerShell บน Windows ได้ ส่วนต้นของบรรทัดคือตัวแปรสภาพแวดล้อมที่การเปิดบัญชีเปลี่ยน ได้แก่ `CLAUDE_CONFIG_DIR` กับ `CCAM_PROFILE` ซึ่งมีทุกครั้ง, `env -u <name>` สำหรับตัวแปรที่ตัดทิ้ง (เช่น `CCAM_RELAY` ที่สืบทอดมา) และถ้าเป็น[บัญชี API key](/features/api) ก็จะมี endpoint โมเดล และแหล่งที่มาของคีย์ (`ANTHROPIC_API_KEY="$WORK_KEY"`) แต่ไม่มีตัวคีย์เองเด็ดขาด:

```console
$ ccam --dry-run work -p "fix the tests"
CLAUDE_CONFIG_DIR=/home/me/.local/share/ccam/profiles/work CCAM_PROFILE=work /home/me/.local/bin/claude --mcp-config=/home/me/.local/share/ccam/groups/default/mcp.json -p 'fix the tests'
```

```console
PS> ccam --dry-run work -p "fix the tests"
& { $saved = @{}; foreach ($k in 'CLAUDE_CONFIG_DIR','CCAM_PROFILE') { $saved[$k] = [Environment]::GetEnvironmentVariable($k) }; $env:CLAUDE_CONFIG_DIR='C:\Users\me\.local\share\ccam\profiles\work'; $env:CCAM_PROFILE='work'; try { $p = Start-Process -FilePath 'C:\Users\me\.local\bin\claude.exe' -ArgumentList '--mcp-config=C:\Users\me\.local\share\ccam\groups\default\mcp.json -p "fix the tests"' -NoNewWindow -Wait -PassThru; $global:LASTEXITCODE = $p.ExitCode } finally { foreach ($k in $saved.Keys) { [Environment]::SetEnvironmentVariable($k, $saved[$k]) } } }
```

บรรทัดของ PowerShell จะคืนค่าตัวแปรกลับเป็นเหมือนเดิมหลังรันเสร็จ แบบเดียวกับ `VAR=x cmd` ในเชลล์ และส่งบรรทัดคำสั่งให้ Claude Code ผ่าน `Start-Process` ทั้ง Windows PowerShell 5.1 และ PowerShell 7 จึงรันได้เหมือนกัน ถ้าการเปิดตั้งตัวแปรใดเป็นค่าว่าง จะมีบรรทัด `#` อยู่ด้านล่างบอกว่า PowerShell ที่เก่ากว่า 7.5 จะลบตัวแปรแบบนี้ทิ้งแทน สำหรับ `claude.cmd` ที่ติดตั้งผ่าน npm บรรทัดนี้จะรันคำสั่ง `cmd.exe` แบบเดียวกับที่การเปิดจริงใช้ ([ดูด้านล่าง](#safety-and-edge-cases)) และอาร์กิวเมนต์ที่การเปิดจริงจะปฏิเสธในกรณีนั้นก็ทำให้การทดลองรันล้มเหลวด้วย

### รันใหม่เมื่อถึงขีดจำกัด

```sh
ccam --fallback work -p "fix the tests"
```

`--fallback` ใช้กับการรันแบบ `-p` และ `--print` เมื่อบัญชีถึงขีดจำกัดการใช้งาน ccam จะรันคำสั่งเดิมอีกครั้งด้วยบัญชีที่เข้าสู่ระบบอยู่และเหลือโควตามากที่สุด แล้วส่งต่อเฉพาะเอาต์พุตของรอบที่รันจนจบ ([ccam ตัดสินใจอย่างไร](/features/next#run-again-at-the-limit)) ถ้าไม่มี `-p` ccam จะหยุดและแนะนำ `ccam next --auto --continue` แทน

## วิธีการทำงาน

การเปิดผ่าน ccam ใช้เวลาเพิ่มประมาณ 4 ms ก่อน Claude Code เริ่มทำงาน ccam อ่าน `~/.config/ccam/config.toml` หาบัญชี ตรวจลิงก์ระหว่างโฟลเดอร์บัญชีกับกลุ่ม เพิ่มเซิร์ฟเวอร์ MCP ของกลุ่ม บันทึกเซสชัน แล้วแทนที่ตัวเองด้วย `claude` โดยตั้ง `CLAUDE_CONFIG_DIR` เป็นโฟลเดอร์ของบัญชี และ `CCAM_PROFILE` เป็นชื่อบัญชี หลังจากนั้นไม่มีส่วนใดของ ccam ทำงานค้างอยู่ เว้นแต่คุณจะเปิด `relay` หรือ [`auto_switch`](/features/auto-switch) ดูทีละขั้นตอนได้ที่[ccam ทำงานอย่างไร](/docs/how-it-works#starting-claude-code)

### Remote Control

`ccam work rc` (หรือ `ccam work remote-control`) เริ่ม Remote Control ของ Claude Code ในชื่อ `work` เซสชัน Remote Control อ่านเซิร์ฟเวอร์ MCP จาก `.claude.json` ของบัญชีเท่านั้น ถ้าบัญชีใช้เซิร์ฟเวอร์ MCP ร่วมกับกลุ่ม ccam จึงเสนอให้คัดลอกเซิร์ฟเวอร์เหล่านั้นไปไว้ในไฟล์นี้ก่อน ([ใช้ Remote Control กับ ccam](/guides/remote-control))

## ความปลอดภัยและกรณีพิเศษ

- ถ้าในเชลล์ตั้ง `CLAUDE_CODE_OAUTH_TOKEN`, `ANTHROPIC_API_KEY` หรือ `ANTHROPIC_AUTH_TOKEN` ไว้ Claude Code อาจใช้คีย์หรือโทเค็นนั้นแทนการเข้าสู่ระบบของบัญชีเอง ccam จึงเตือนทาง standard error ก่อนเริ่ม (`ccam: $ANTHROPIC_API_KEY is set, so Claude Code may use that key instead of work's login…`) ccam แค่อ่านตัวแปรเหล่านี้ ส่วน[บัญชี API key](/features/api)จะล้างตัวแปรเหล่านี้ทิ้งแทน
- ถ้าระบุชื่อหรือหมายเลขที่ไม่มีอยู่ ccam จะหยุดพร้อมข้อความ `no account "<name>"` และแนะนำให้ดู `ccam list` ถ้ายังไม่มีบัญชีเลย ccam จะบอกให้เพิ่มบัญชีด้วย `ccam add <name>`
- ถ้าพาธที่ใช้ร่วมกันกลายเป็นไฟล์ธรรมดาหรือชี้ไปผิดที่ ccam จะหยุดด้วย `stopped because of share link problems:` แสดงรายการปัญหา และขอให้รัน `ccam doctor --fix` ทั้งนี้ ccam ไม่ย้ายข้อมูลใด ๆ ระหว่างเปิดบัญชี
- ถ้ามีเซสชัน Claude Code อื่นที่ใช้ประวัติการสนทนาร่วมกับบัญชีนี้ (อยู่กลุ่มเดียวกัน) กำลังทำงานในโฟลเดอร์เดียวกัน ccam จะเตือนว่าประวัติอาจปนกัน แล้วถาม `Run anyway? [y/N]` การเทียบโฟลเดอร์จะแปลงลิงก์สัญลักษณ์เป็นพาธจริงก่อน ถ้าไม่มีเทอร์มินัล (อินพุตมาตรฐานจาก `/dev/null` ถือว่าไม่มี) หรือรันจากงานเบื้องหลัง ccam จะแสดงคำเตือนแล้วทำงานต่อ การรัน `-p` ใหม่จะเริ่มการสนทนาของตัวเอง จึงไม่มีคำเตือน ส่วน `--version`, `--help` และคำสั่งย่อยที่ไม่เปิดการสนทนา เช่น `mcp`, `auth` หรือ `plugin` ccam จะไม่ตรวจเลย
- `--dry-run` ข้ามการซิงก์ MCP การแจ้งเซิร์ฟเวอร์ใหม่ หมายเหตุของ `mcp list` การตรวจประวัติ เครื่องหมายเซสชัน ชื่อหน้าต่างเทอร์มินัล และเวลาที่ใช้ล่าสุด และไม่ exec แต่ยังตรวจลิงก์ที่ใช้ร่วมกัน และสร้างลิงก์ที่หายไปเหมือนการเปิดปกติ
- ถ้ารัน `ccam work rc` ขณะที่ `work` ทำงานอยู่แล้ว ccam จะไม่แตะ `.claude.json` แจ้งให้ทราบ และเริ่ม Remote Control โดยไม่มีเซิร์ฟเวอร์ของกลุ่ม ให้รันอีกครั้งหลังเซสชันจบเพื่อคัดลอกเซิร์ฟเวอร์ เมื่อใช้ `--dry-run` จะพิมพ์ข้อความแต่ไม่ถามและไม่คัดลอก
- เมื่อตั้ง `mcp_strategy = "sync"` ถ้าซิงก์ไม่สำเร็จ ccam จะพิมพ์ `ccam: MCP sync failed (launching anyway): …` และ Claude Code จะเริ่มด้วยเซิร์ฟเวอร์ที่มีอยู่เดิม
- บน Windows `claude.cmd` ที่ติดตั้งผ่าน npm จะรันใน `cmd.exe` ด้วยพาธเต็ม และใส่เครื่องหมายคำพูดครอบทุกอาร์กิวเมนต์ เพื่อไม่ให้ `cmd.exe` ตีความอาร์กิวเมนต์ใดเป็นไวยากรณ์ของตัวเอง (`&`, `%PATH%`) อาร์กิวเมนต์ที่มีตัวขึ้นบรรทัดใหม่ส่งด้วยวิธีนี้ไม่ได้ ccam จึงปฏิเสธ พร้อมแนะนำให้ติดตั้ง Claude Code แบบเนทีฟ

## หัวข้อที่เกี่ยวข้อง

- [คำสั่งลัด](/features/shortcuts)
- [บัญชีตามโฟลเดอร์](/features/folder)
- [แดชบอร์ด](/features/dashboard)
- [ccam ทำงานอย่างไร](/docs/how-it-works)
- [ใช้ Remote Control กับ ccam](/guides/remote-control)
- [ข้อมูลอ้างอิงคำสั่ง](/docs/commands)
