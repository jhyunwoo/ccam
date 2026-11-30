---
title: "ใช้ Remote Control กับ ccam"
description: "เริ่ม Remote Control ของ Claude Code ด้วยบัญชีใดก็ได้ผ่าน ccam <name> rc ดูว่าตัวเลือกไหนมีผล ทำไม ccam เสนอคัดลอกเซิร์ฟเวอร์ MCP ที่ใช้ร่วมกัน และวิธีแก้ปัญหา"
updated: 2026-11-29
order: 3
translation: machine
sourceHash: "e00b1dda83c0"
---

`ccam work rc` เริ่ม Remote Control ของ Claude Code ในชื่อบัญชี `work` คุณจึงควบคุมเซสชันบนคอมพิวเตอร์เครื่องนี้ได้จาก claude.ai/code หรือแอป Claude บนมือถือ คำสั่งนี้ทำงานเหมือน `claude rc` ต่างกันแค่ข้อเดียว คือถ้าบัญชีใช้เซิร์ฟเวอร์ MCP ร่วมกับกลุ่ม ccam จะถามหนึ่งครั้งว่าจะคัดลอกเซิร์ฟเวอร์เหล่านั้นลงใน `.claude.json` ของบัญชีหรือไม่ เพราะเซสชันของ Remote Control อ่านเซิร์ฟเวอร์จากไฟล์นี้ที่เดียว

## เริ่มใช้งาน

```sh
ccam work rc
ccam 2 rc
ccam work remote-control
```

`ccam work rc` เริ่ม Remote Control ในชื่อบัญชี `work` ส่วน `ccam 2 rc` เริ่มในชื่อบัญชีหมายเลข 2 ใน `ccam list` และ `remote-control` คือชื่อเต็มของ `rc` [คำสั่งลัด](/features/shortcuts)ใช้ได้แบบเดียวกัน `ccwork rc` ก็คือ `ccam work rc` ให้รันคำสั่งในโฟลเดอร์ที่ต้องการทำงาน แล้วเปิด claude.ai/code หรือแอป Claude ที่เข้าสู่ระบบด้วยบัญชี Claude เดียวกับ `work`

```sh
ccam work rc --name laptop
ccam work rc --spawn worktree
```

ตัวเลือกที่อยู่หลัง `rc` จะส่งถึง Remote Control ตามเดิม `--name laptop` ตั้งชื่อเซสชันที่แสดงใน claude.ai/code และ `--spawn worktree` เริ่มเซสชันใหม่แต่ละเซสชันใน git worktree ของตัวเอง ([ตัวเลือกของ Remote Control](#remote-control-options))

```sh
ccam --dry-run work rc
```

`--dry-run` ที่อยู่ก่อนชื่อบัญชีจะพิมพ์คำสั่งออกมาแทนการรันจริง ([ตัวเลือกของ ccam](#ccam-options-and-settings))

## ตัวเลือก

คำสั่งนี้มีตัวเลือกสองแบบ แบบแรกเป็นของ ccam เอง ซึ่งอยู่ก่อนชื่อบัญชีหรืออยู่ในการตั้งค่าของ ccam แบบที่สองเป็นของ Remote Control ซึ่งอยู่หลัง `rc` และส่งถึง Claude Code ตามเดิม

### ตัวเลือกและการตั้งค่าของ ccam

| ตัวเลือกหรือการตั้งค่า | หน้าที่ | ค่าเริ่มต้น |
| --- | --- | --- |
| `--dry-run` (ก่อนชื่อบัญชี) | พิมพ์ตัวแปรสภาพแวดล้อมและคำสั่ง พร้อมข้อความแจ้งเรื่อง MCP ถ้ามี ไม่ถามและไม่คัดลอกอะไร | ปิด |
| `mcp_strategy = "sync"` ที่ด้านบนของ `~/.config/ccam/config.toml` | คัดลอกเซิร์ฟเวอร์ของกลุ่มลงใน `.claude.json` ก่อนเริ่มทุกครั้ง ไม่ว่าจะเป็น Remote Control หรือไม่ จึงไม่มีคำถามเลย | `"flag"` |
| `ccam group leave <group> work` | นำบัญชีออกจากกลุ่มที่ใช้ MCP ร่วมกับบัญชีนั้น ccam จะคัดลอกเซิร์ฟเวอร์ของกลุ่มลงใน `.claude.json` ของบัญชีให้เป็นของบัญชีเอง Remote Control จึงได้เซิร์ฟเวอร์ครบและไม่มีคำถาม ถ้าใส่ `--fresh` บัญชีจะเริ่มใหม่โดยมีแค่เซิร์ฟเวอร์ของตัวเอง | อยู่ใน `default` |

ถ้าบัญชีใช้เซิร์ฟเวอร์ MCP ร่วมกัน แต่ `.claude.json` ของบัญชียังไม่มีรายชื่อเซิร์ฟเวอร์ชุดล่าสุดของกลุ่ม หรือเซิร์ฟเวอร์ที่เคยคัดลอกไว้หายไปจากไฟล์ ccam จะถาม `Copy them into .claude.json (a backup is kept; the account's own servers stay)? [y/N]` ตอบ `y` เพื่อคัดลอก ส่วน `N` หรือ Enter จะเริ่มโดยไม่มีเซิร์ฟเวอร์เหล่านั้น

### ตัวเลือกของ Remote Control

ทุกอย่างหลัง `rc` เป็นของ Claude Code ตารางนี้คือตัวเลือกของ `claude remote-control` ใน Claude Code 2.1.304 ส่วนรายการของเวอร์ชันที่คุณใช้ ดูได้ด้วย `ccam work rc --help`

| ตัวเลือก | หน้าที่ |
| --- | --- |
| `--name <name>` | ชื่อเซสชันที่แสดงใน claude.ai/code |
| `--remote-control-session-name-prefix <prefix>` | คำนำหน้าของชื่อเซสชันที่สร้างให้อัตโนมัติ (ค่าเริ่มต้น: ชื่อโฮสต์) |
| `-c`, `--continue` | กลับไปเชื่อมต่อกับเซสชันล่าสุดที่ Remote Control บันทึกไว้สำหรับโฟลเดอร์นี้ ภายในราว 4 ชั่วโมง |
| `--session-id <id>` | กลับไปเชื่อมต่อกับเซสชันที่ระบุ |
| `--permission-mode <mode>` | โหมดสิทธิ์ของเซสชันใหม่: `acceptEdits`, `auto`, `bypassPermissions`, `default`, `dontAsk` หรือ `plan` |
| `--spawn <mode>` | `same-dir` (ค่าเริ่มต้น), `worktree` (git worktree แยกให้แต่ละเซสชัน) หรือ `session` (เซสชันเดียว และออกเมื่อเซสชันนั้นจบ) |
| `--capacity <N>` | จำนวนเซสชันที่ทำงานพร้อมกันได้สูงสุดในโหมด `same-dir` และ `worktree` (ค่าเริ่มต้น 32) |
| `--[no-]create-session-in-dir` | สร้างเซสชันแรกในโฟลเดอร์ปัจจุบันตอนเริ่ม (ค่าเริ่มต้นเปิด) |
| `--[no-]chrome` | ใช้ Claude in Chrome กับเซสชันใหม่ (ค่าเริ่มต้นปิด) |
| `-d`, `--debug`, `--debug-file <path>`, `-v`, `--verbose` | เอาต์พุตสำหรับดีบักและแบบละเอียด |

ccam อ่านคำสั่งของ Claude Code แบบเดียวกับที่ Claude Code อ่าน คือข้ามตัวเลือกไปพร้อมกับค่าของตัวเลือกนั้น `ccam work rc --name laptop` และ `ccam work --model opus rc` จึงเริ่ม Remote Control ได้ทั้งคู่ ตัวเลือกที่ ccam ไม่รู้จักจะถือว่าไม่มีค่าตามหลัง เพื่อความแน่นอน ให้วาง `rc` ไว้ต่อจากชื่อบัญชีทันที

## ccam ทำอะไรบ้าง

การเริ่มเป็นไปตามขั้นตอนปกติ ([การสลับบัญชี](/features/launch)) ต่างกันแค่ขั้นตอน MCP:

<!-- motion:launch-rc -->

1. ccam หาบัญชี ตรวจลิงก์ที่ใช้ร่วมกัน และหาตำแหน่งของ `claude` เหมือนการเริ่มทุกครั้ง
2. ccam เห็นว่าคำสั่งคือ `rc` หรือ `remote-control` จึงไม่ใส่ `--mcp-config`
3. ถ้าบัญชีใช้เซิร์ฟเวอร์ MCP ร่วมกัน ccam จะเทียบ `mcp.json` ของกลุ่มกับ `sync-stamp` ใน `~/.local/state/ccam/mcp/work/` และตรวจว่าเซิร์ฟเวอร์ทุกตัวของกลุ่มยังอยู่ใน `.claude.json` ถ้า `.claude.json` มีเซิร์ฟเวอร์ชุดล่าสุดอยู่แล้ว หรือกลุ่มไม่มีเซิร์ฟเวอร์เลย ก็ข้ามไปขั้นที่ 6 ทันที
4. ถ้าไม่ใช่ ccam จะบอกชื่อเซิร์ฟเวอร์ที่เซสชันจะขาดไป:

   ```console
   $ ccam work rc
   ccam: Remote Control sessions only get MCP servers stored in account work's .claude.json, not the shared MCP servers (ctx, fs).
   Copy them into .claude.json (a backup is kept; the account's own servers stay)? [y/N]
   ```

5. ถ้าตอบ `y` ccam จะสำรอง `.claude.json` ไว้ ถือล็อกของ Claude Code เอง เพิ่มเซิร์ฟเวอร์ของกลุ่มลงใน `mcpServers` และเก็บเซิร์ฟเวอร์อื่นของบัญชีไว้ตามเดิม ถ้าบัญชีมีเซิร์ฟเวอร์ของตัวเองที่ชื่อซ้ำกับเซิร์ฟเวอร์ของกลุ่ม ccam จะเก็บของบัญชีไว้และแจ้งให้ทราบ ถ้าตอบ `N` ไม่มีเทอร์มินัล หรือบัญชีกำลังทำงานอยู่ ccam จะไม่เปลี่ยนอะไรและแจ้งว่า:

   ```console
         Starting without them. To copy them before every launch instead, set mcp_strategy = "sync" in ~/.config/ccam/config.toml
   ```

6. ccam บันทึกเซสชัน ตั้ง `CLAUDE_CONFIG_DIR` เป็นโฟลเดอร์ของบัญชี แล้วแทนที่ตัวเองด้วย `claude rc` ผ่าน `exec`

จากนั้น Remote Control จะทำงานค้างไว้เป็นเซิร์ฟเวอร์ ทุกเซสชันที่เซิร์ฟเวอร์เริ่มให้คุณเป็นโปรเซสลูกของโปรเซสนั้น จึงทำงานในชื่อ `work` ใช้การเข้าสู่ระบบ การตั้งค่า และประวัติการสนทนาของ `work` และนับรวมในขีดจำกัดการใช้งานของ `work` ตราบใดที่เซิร์ฟเวอร์ Remote Control ที่ ccam เริ่มไว้ยังทำงาน ccam จะถือว่าบัญชีนั้นกำลังทำงานอยู่ ส่วนเซิร์ฟเวอร์ที่เริ่มด้วย `claude remote-control` แบบปกติจะนับเฉพาะตอนที่มีเซสชันอยู่ เพราะ ccam มองไม่เห็นเซิร์ฟเวอร์ที่ยังไม่มีเซสชัน

ลองทดลองรันแล้วจะเห็นความต่าง การเริ่มปกติส่งเซิร์ฟเวอร์ของกลุ่มไปเป็นอาร์กิวเมนต์ แต่ Remote Control ไม่ส่ง:

```console
$ ccam --dry-run work
CLAUDE_CONFIG_DIR=/home/me/.local/share/ccam/profiles/work CCAM_PROFILE=work /home/me/.local/bin/claude --mcp-config=/home/me/.local/share/ccam/groups/default/mcp.json
$ ccam --dry-run work rc
ccam: Remote Control sessions only get MCP servers stored in account work's .claude.json, not the shared MCP servers (ctx, fs).
      Starting without them. To copy them before every launch instead, set mcp_strategy = "sync" in ~/.config/ccam/config.toml
CLAUDE_CONFIG_DIR=/home/me/.local/share/ccam/profiles/work CCAM_PROFILE=work /home/me/.local/bin/claude rc
```

## ทำไมจึงทำงานแบบนี้

**Remote Control ไม่รับ `--mcp-config`** ในการเริ่มปกติ ccam ส่งเซิร์ฟเวอร์ของกลุ่มให้ Claude Code ในรูป `--mcp-config=<path>` และไม่เขียนไฟล์ของ Claude Code เลย แต่ `claude remote-control` ปฏิเสธตัวเลือกนี้เมื่อวางไว้ก่อนชื่อคำสั่ง และหลังชื่อคำสั่งก็ไม่รับเช่นกัน ก่อน ccam 0.6.0 `ccam work rc` จึงล้มเหลวกับทุกบัญชีที่ใช้เซิร์ฟเวอร์ MCP ร่วมกัน ตอนนี้ ccam ไม่ใส่ตัวเลือกนี้แล้ว

**เซสชันของ Remote Control อ่านเซิร์ฟเวอร์จาก `.claude.json` เท่านั้น** เซสชันที่ Remote Control เริ่มไม่ได้รับตัวเลือกจากบรรทัดคำสั่งต่อมา ที่เดียวที่เซสชันเหล่านี้หาเซิร์ฟเวอร์ MCP ระดับผู้ใช้เจอคือ `.claude.json` ของบัญชี ไฟล์นี้ยังเก็บรายละเอียดการเข้าสู่ระบบของบัญชีและสถานะของแต่ละโฟลเดอร์ไว้ด้วย ccam จึงลิงก์ไฟล์นี้ไปยังสำเนาที่ใช้ร่วมกันแบบที่ทำกับ `settings.json` ไม่ได้ การคัดลอกเซิร์ฟเวอร์ลงในไฟล์นี้เป็นทางเดียวที่จะให้เซสชันได้รายการที่ใช้ร่วมกัน

**ccam ถามก่อนเขียน** ด้วยกลยุทธ์ flag ที่เป็นค่าเริ่มต้น ccam จะไม่แตะ `.claude.json` ตอนเริ่ม Remote Control เป็นการเริ่มแบบเดียวที่ต้องเขียนลงไฟล์นี้ ccam จึงถามก่อน เก็บข้อมูลสำรองไว้ และไม่แตะส่วนอื่นนอกจาก `mcpServers` (นอกเหนือจากการเริ่ม การเลิกหรือกลับมาใช้ MCP ร่วมกัน และ `ccam mcp import` ก็เขียนลงไฟล์นี้เช่นกัน ตามที่แผนของคำสั่งเหล่านั้นบอกไว้)

**ไม่เขียนระหว่างที่บัญชีกำลังทำงาน** Claude Code เขียน `.claude.json` ใหม่ระหว่างเซสชัน การแก้ไขจากภายนอกจึงอาจหายไปหรือถูกเขียนทับ ccam จึงข้ามการคัดลอกเมื่อบัญชีมีเซสชันใดทำงานอยู่ รวมถึงเซิร์ฟเวอร์ Remote Control ตัวอื่น และ Claude Code ที่เริ่มโดยไม่ผ่าน ccam

**ถามครั้งเดียวต่อการเปลี่ยนแปลงหนึ่งครั้ง** หลังคัดลอกแล้ว `sync-stamp` จะเก็บเวลาแก้ไขล่าสุดของ `mcp.json` ของกลุ่มไว้ ccam จะถามอีกครั้งก็ต่อเมื่อไฟล์นั้นเปลี่ยน เช่น หลัง `ccam mcp add` หรือเมื่อเซิร์ฟเวอร์ที่คัดลอกไว้หายไปจาก `.claude.json` ถ้าตอบ `N` ก็ยังไม่มีสำเนา ccam จึงถามทุกครั้งที่เริ่ม Remote Control

**`ccam mcp` คอยอัปเดตสำเนาให้ทันสมัย** ถ้าชื่อซ้ำกัน รายการใน `.claude.json` จะมีผลเหนือ `--mcp-config` สำเนาเก่าจึงอาจบังนิยามที่ใหม่กว่าได้แม้ในการเริ่มปกติ `ccam mcp add`, `add-json`, `remove` และ `import` รวมถึง `ccam migrate` จึงอัปเดตสำเนาของทุกบัญชีที่ไม่ได้ทำงานอยู่ และแจ้งเมื่อสำเนาเปลี่ยน:

```console
$ ccam mcp add ctx --url https://mcp.context7.com/mcp
✓ ctx added in group default — applies from the next launch
✓ Updated the copy in account work's .claude.json (made for Remote Control)
```

**ถ้าไม่มีเทอร์มินัล ถือว่าตอบไม่** Remote Control มักรันจากสคริปต์ เซอร์วิส หรือ `nohup` ซึ่งไม่มีใครตอบคำถามได้ ccam จึงเริ่มโดยไม่มีเซิร์ฟเวอร์เหล่านั้นแทนที่จะรอ

## ปัญหาและวิธีแก้

### เซสชันของ Remote Control ไม่มีเซิร์ฟเวอร์ MCP ที่ใช้ร่วมกัน

อาจเป็นเพราะตอบคำถามว่า `N` ตอนนั้นไม่มีเทอร์มินัล หรือบัญชีกำลังทำงานอยู่ ให้หยุด Remote Control ปิดเซสชันอื่นของบัญชี แล้วรัน `ccam work rc` อีกครั้งในเทอร์มินัล และตอบ `y` ถ้าไม่อยากให้ถามอีก ให้ตั้ง `mcp_strategy = "sync"` ใน `~/.config/ccam/config.toml` เซสชันที่ทำงานอยู่จะใช้เซิร์ฟเวอร์ชุดเดิมไปจนจบ หลังคัดลอกแล้วจึงต้องเริ่มเซสชันใหม่

### "Account work is running, so its .claude.json is left alone"

ยังมีเซสชันของ `work` เปิดอยู่ อาจเป็น `ccam work` ปกติ คำสั่งลัด หรือเซิร์ฟเวอร์ Remote Control อีกตัว ให้ออกจากเซสชันนั้นแล้วรัน `ccam work rc` ใหม่ เซสชันของบัญชีอื่นไม่นับ

### ccam ถามทุกครั้ง

แปลว่ายังไม่ได้คัดลอกเซิร์ฟเวอร์ ตอบ `y` สักครั้ง หรือตั้ง `mcp_strategy = "sync"` ถ้าไม่ต้องการเซิร์ฟเวอร์เหล่านี้ใน Remote Control เลย ให้เลิกใช้ MCP ร่วมกันกับบัญชีนั้นโดยไม่เก็บเซิร์ฟเวอร์ไว้ ด้วย `ccam group leave default work --fresh` หรือแยก MCP ไปไว้ในกลุ่มเฉพาะที่บัญชีนั้นไม่ได้เป็นสมาชิก ส่วน `ccam group leave` แบบไม่มีตัวเลือกจะคัดลอกเซิร์ฟเวอร์ของกลุ่มลงใน `.claude.json` ของบัญชี Remote Control จึงยังได้เซิร์ฟเวอร์เหล่านั้น

### `ccam work rc` ล้มเหลวทันทีพร้อมข้อผิดพลาดเกี่ยวกับ `--mcp-config`

ccam ที่ใช้อยู่เก่ากว่า 0.6.0 และส่ง `--mcp-config` ให้ Remote Control ให้รัน `ccam update` ถ้าใช้ ccam เวอร์ชันปัจจุบันแล้วยังเจอข้อผิดพลาดเดียวกัน แปลว่ามีตัวเลือกที่ ccam ไม่รู้จักพร้อมค่าวางอยู่ก่อน `rc` และ ccam เข้าใจผิดว่าค่านั้นคือคำสั่ง ให้วาง `rc` ไว้ต่อจากชื่อบัญชีทันที

### การเปลี่ยนแปลงด้วย `ccam mcp` ไปไม่ถึง Remote Control

`ccam mcp add` และ `remove` อัปเดตสำเนาเฉพาะในบัญชีที่ไม่ได้ทำงานอยู่ และแจ้งไว้ว่า `Note: account work is running, so the copy in its .claude.json stays as it was until its next Remote Control launch.` ให้หยุด Remote Control แล้วเริ่มใหม่ ccam จะเห็นว่า `mcp.json` เปลี่ยนไปและถามอีกครั้ง

### ได้เซิร์ฟเวอร์ที่ตั้งไว้เองแทนเซิร์ฟเวอร์ของกลุ่ม

ถ้าบัญชีมีเซิร์ฟเวอร์ของตัวเองที่ชื่อซ้ำกับเซิร์ฟเวอร์ของกลุ่ม การคัดลอกจะคงเซิร์ฟเวอร์ของบัญชีไว้และแจ้งว่า `account work has its own MCP servers fs, so group default's servers with those names are not copied there` ถ้าต้องการใช้ของกลุ่ม ให้ลบของบัญชีออก (`claude mcp remove -s user <name>`) ถ้าต้องการให้ทุกบัญชีใช้เวอร์ชันของคุณ ให้ย้ายเข้ากลุ่มด้วย `ccam mcp import work <server> --force` ข้อมูลสำรองของ `.claude.json` อยู่ใน `~/.local/state/ccam/mcp/work/backups/` ซึ่งเก็บไว้ห้าชุดล่าสุด

### อยากลบเซิร์ฟเวอร์ที่คัดลอกไว้

`ccam mcp remove <server>` ลบเซิร์ฟเวอร์ออกจากกลุ่มและจากทุกสำเนา ถ้าต้องการกลับไปเป็นเหมือนก่อนคัดลอก ให้กู้ข้อมูลสำรองล่าสุดจาก `~/.local/state/ccam/mcp/work/backups/` ขณะที่บัญชีไม่มีเซสชันทำงานอยู่

### Remote Control ถามว่าจะเชื่อถือโฟลเดอร์หรือไม่ หรือออกไปเมื่อไม่มีเทอร์มินัล

Claude Code เก็บการเชื่อถือโฟลเดอร์แยกตามบัญชีไว้ใน `.claude.json` โฟลเดอร์ที่คุณเชื่อถือไว้ในชื่อ `personal` จึงเป็นโฟลเดอร์ใหม่สำหรับ `work` ให้รัน `ccam work` ในโฟลเดอร์นั้นหนึ่งครั้งแล้วกดยอมรับ จากนั้นจึงเริ่ม Remote Control ที่นั่น

### "You must be logged in with a Claude account that has a subscription"

Remote Control ต้องเข้าสู่ระบบด้วยบัญชี Claude ที่สมัครสมาชิกไว้ ตรวจอีเมลของบัญชีใน `ccam list` และถ้าจำเป็นให้เข้าสู่ระบบใหม่ด้วย `ccam login work`

### เซสชันไม่ขึ้นในโทรศัพท์

แอป Claude หรือ claude.ai/code เข้าสู่ระบบด้วยบัญชี Claude อื่นอยู่ ลองเทียบกับอีเมลที่ `ccam list` แสดงสำหรับ `work`

### ccam เตือนว่ามีเซสชัน Claude Code อื่นใช้ประวัติการสนทนาร่วมกันอยู่ในโฟลเดอร์นี้

มีบัญชีอื่นในกลุ่มที่ใช้ประวัติร่วมกันกำลังทำงานอยู่ในโฟลเดอร์เดียวกัน ถ้าทั้งสองบัญชีทำงานต่อในการสนทนาเดียวกัน ประวัติอาจปนกันได้ ให้ตอบ `y` เฉพาะเมื่อทั้งสองฝั่งจะทำงานกับการสนทนาคนละอัน หรือเริ่ม Remote Control ในโฟลเดอร์อื่น

## หัวข้อที่เกี่ยวข้อง

- [การสลับบัญชี](/features/launch)
- [เซิร์ฟเวอร์ MCP ที่ใช้ร่วมกัน](/features/mcp)
- [การใช้ร่วมกันระหว่างบัญชี](/features/share)
- [การเพิ่มบัญชี](/features/accounts)
