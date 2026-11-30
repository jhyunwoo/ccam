---
title: "เซิร์ฟเวอร์ MCP ที่ใช้ร่วมกัน"
description: "ใช้ ccam mcp add, add-json, list, remove และ import ดูแลรายการเซิร์ฟเวอร์ MCP ชุดเดียวต่อกลุ่ม แล้วส่งให้แต่ละบัญชีผ่าน --mcp-config หรือซิงก์ลงในบัญชี"
updated: 2026-11-29
order: 11
translation: machine
sourceHash: "09361c508190"
---

ใช้ `ccam mcp` เพิ่มเซิร์ฟเวอร์ MCP ครั้งเดียวให้ได้ทุกบัญชี และใช้ `ccam mcp import` เพื่อให้บัญชีอื่นใช้เซิร์ฟเวอร์ที่คุณเพิ่มไว้ในเซสชันหนึ่งร่วมด้วย Claude Code เก็บเซิร์ฟเวอร์ MCP ระดับผู้ใช้ไว้ใน `.claude.json` ซึ่งเป็นไฟล์เดียวกับที่เก็บการเข้าสู่ระบบของบัญชี ไฟล์นี้จึงใช้ร่วมกันระหว่างบัญชีไม่ได้ ccam เลยเก็บเซิร์ฟเวอร์ที่ใช้ร่วมกันไว้ในไฟล์ของกลุ่มชื่อ `mcp.json` แทน แล้วส่งไฟล์นี้ให้ทุกบัญชีในกลุ่มตอนเริ่ม

## วิธีใช้

`ccam mcp list` ไม่เปลี่ยนแปลงอะไร จึงรับ `--dry-run` ได้ ส่วน `add`, `add-json`, `remove` และ `import` จะปฏิเสธตัวเลือกนี้โดยไม่เปลี่ยนแปลงอะไร ใส่ `-h` หรือ `--help` ต่อท้ายคำสั่งใดก็ได้ในกลุ่มนี้เพื่อดูวิธีใช้ของคำสั่งนั้น

### เพิ่มเซิร์ฟเวอร์

```sh
ccam mcp add fs -- npx -y @modelcontextprotocol/server-filesystem ~/code
ccam mcp add db -e PGHOST=localhost -- pg-mcp
```

`ccam mcp add <name> -- <command>` เพิ่มเซิร์ฟเวอร์แบบ local (stdio) ซึ่ง Claude Code จะรันคำสั่งที่อยู่หลัง `--` พร้อมอาร์กิวเมนต์ของคำสั่งนั้น ส่วน `-e` หรือ `--env KEY=VALUE` ใช้กำหนดตัวแปรสภาพแวดล้อมให้คำสั่งนั้น และใส่ซ้ำได้หลายครั้ง

```sh
ccam mcp add ctx --url https://mcp.context7.com/mcp --header 'Authorization: Bearer …'
ccam mcp add docs --url https://example.com/sse --transport sse
```

`--url` เพิ่มเซิร์ฟเวอร์ระยะไกลที่ Claude Code เชื่อมต่อผ่านเครือข่าย โดย `--transport` กำหนดวิธีเชื่อมต่อ เป็น `http` ซึ่งเป็นค่าเริ่มต้น หรือ `sse` ก็ได้ ส่วน `--header 'Name: value'` จะส่ง HTTP header ไปกับทุกคำขอ เช่น โทเค็น และใส่ซ้ำได้หลายครั้ง `add` ต้องมีคำสั่งหลัง `--` หรือ `--url` อย่างใดอย่างหนึ่ง ไม่อย่างนั้นจะล้มเหลวพร้อมข้อความ `a command to run (after --) or --url is required` ส่วน `--header` ใช้ได้เฉพาะกับเซิร์ฟเวอร์ที่ใช้ `--url` และ `--env` ใช้ได้เฉพาะกับเซิร์ฟเวอร์ที่รันคำสั่ง

การเปลี่ยนแปลงจะมีผลตั้งแต่การเริ่มครั้งถัดไปของแต่ละบัญชี ส่วนเซสชันที่กำลังทำงานอยู่จะใช้เซิร์ฟเวอร์ชุดที่มีตอนเริ่มต่อไป:

```console
$ ccam mcp add fs -- npx -y @modelcontextprotocol/server-filesystem ~/code
✓ fs added in group default — applies from the next launch
```

ถ้าเพิ่มชื่อที่กลุ่มมีอยู่แล้ว ccam จะแทนที่นิยามเดิมและพิมพ์ `updated` แทน `added` เซิร์ฟเวอร์จะไปถึงบัญชีก็ต่อเมื่อบัญชีอยู่ในกลุ่มนั้น และกลุ่มใช้ MCP ร่วมกัน (`ccam group set <group> --add mcp`) ถ้ากลุ่มไม่ได้ใช้ MCP ร่วมกัน `add` จะแจ้งให้ทราบ

### เพิ่มเซิร์ฟเวอร์จาก JSON

```sh
ccam mcp add-json gh '{"type":"http","url":"https://api.githubcopilot.com/mcp/"}'
```

`ccam mcp add-json` รับ JSON แบบเดียวกับ `claude mcp add-json` นิยามต้องเป็นออบเจกต์ที่มี `command` หรือ `url`

### เลือกกลุ่ม

```sh
ccam mcp add tools -g team -- tools-mcp
```

`-g` หรือ `--group` ใส่เซิร์ฟเวอร์ไว้ในกลุ่มอื่น ถ้าไม่ใส่ตัวเลือกนี้ `add`, `add-json` และ `remove` จะใช้กลุ่มที่บัญชีใช้ MCP ร่วมกันอยู่ ถ้ามีกลุ่มแบบนี้อยู่กลุ่มเดียว ไม่อย่างนั้นก็ใช้ `default` ส่วน `import` ใช้กลุ่มที่บัญชีใช้ MCP ร่วมกันเสมอ และ `list` ก็แสดงทุกกลุ่มอยู่แล้ว `-g` จึงไม่มีผลกับสองคำสั่งนี้

### ดูรายการและลบเซิร์ฟเวอร์

```sh
ccam mcp list
ccam mcp remove ctx
```

`ccam mcp list` แสดงเซิร์ฟเวอร์ของทุกกลุ่ม:

```console
$ ccam mcp list
group default (work, side)
  ctx                  http https://mcp.context7.com/mcp
  fs                   stdio npx -y @modelcontextprotocol/server-filesystem /home/me/code
only in account work: pg
only in account side, for /home/me/code/app only: notes
```

ใต้รายการกลุ่ม คำสั่งนี้จะบอกชื่อทุกเซิร์ฟเวอร์ที่ไม่ได้ไปถึงบัญชีอื่น:

- `only in account work: pg` สำหรับเซิร์ฟเวอร์ที่บัญชีเพิ่มไว้ใช้เอง
- `only in account side, for /home/me/code/app only: notes` สำหรับเซิร์ฟเวอร์ที่เพิ่มไว้ใช้เฉพาะโฟลเดอร์เดียว (`claude mcp add` แบบปกติ ดูด้านล่าง)
- `account work has its own …, used in its sessions in place of the group's` เมื่อบัญชีมีเซิร์ฟเวอร์ของตัวเองที่ชื่อซ้ำกับเซิร์ฟเวอร์ของกลุ่ม
- `.mcp.json` ของโฟลเดอร์นี้ พร้อมรายชื่อบัญชีที่ยังรอการอนุมัติอยู่ (`waiting for approval in`)
- เซิร์ฟเวอร์ที่เป็น `in no account, only in ~/.claude.json (plain claude's)` พร้อมคำสั่ง [`ccam migrate --mcp`](/features/migrate) สำหรับคัดลอกเซิร์ฟเวอร์เหล่านั้น

`ccam mcp remove ctx` ลบเซิร์ฟเวอร์ออกจากกลุ่ม และออกจากสำเนาที่การเริ่ม Remote Control สร้างไว้ใน `.claude.json` ของบัญชีต่าง ๆ ด้วย

### ให้บัญชีอื่นใช้เซิร์ฟเวอร์ของบัญชีร่วมด้วย

```sh
ccam mcp import work
ccam mcp import work gh --force
```

`ccam mcp import work` ย้ายเซิร์ฟเวอร์ที่มีเฉพาะใน `work` รวมถึงเซิร์ฟเวอร์ที่มีไว้ใช้เฉพาะโฟลเดอร์เดียว เข้าไปในกลุ่มที่บัญชีนี้ใช้ MCP ร่วมกัน แล้วลบออกจาก `.claude.json` ของบัญชีหลังสำรองไฟล์ไว้ ccam จะข้ามเซิร์ฟเวอร์ที่กลุ่มใช้ชื่อเดียวกันอยู่แล้วแต่นิยามต่างกัน ถ้าใส่ `--force` ccam จะแทนที่นิยามของกลุ่มแทน หลังบันทึก `mcp.json` เดิมไว้ และ `--keep-local` จะเก็บรายการเดิมไว้ใน `.claude.json` ของบัญชีต่อ ([รายละเอียด](#leaving-and-joining))

## วิธีการทำงาน

ไฟล์ที่เกี่ยวข้อง:

- `~/.local/share/ccam/groups/<group>/mcp.json`: เซิร์ฟเวอร์ที่ใช้ร่วมกันในรูป `{"mcpServers": {…}}` ซึ่งเป็นรูปแบบที่ `--mcp-config` อ่าน ccam เขียนไฟล์นี้ผ่านไฟล์ชั่วคราวแล้วเปลี่ยนชื่อ โดยตั้งโหมด `0600` เพราะรายการเซิร์ฟเวอร์มักมี API key อยู่ด้วย และเขียนเฉพาะตอนถือล็อก `<group>/.mcp.json.lock` อยู่เท่านั้น คำสั่ง `ccam mcp add` สองคำสั่งที่รันพร้อมกันจึงเก็บเซิร์ฟเวอร์ของตัวเองไว้ได้ทั้งคู่
- `~/.local/share/ccam/profiles/<name>/.claude.json`: ไฟล์ของ Claude Code เองที่เก็บเซิร์ฟเวอร์ของบัญชี ccam อ่านเฉพาะค่า `mcpServers` โดยสแกนหาคีย์นั้นคีย์เดียว และไม่แยกวิเคราะห์ทั้งไฟล์ในเส้นทางการเริ่มเลย
- `~/.local/state/ccam/mcp/<name>/`: ไฟล์ `seen`, `sync-stamp` (มีแฮชของทุกสำเนาที่ ccam เขียน เพื่อแยกสำเนาที่ไม่มีใครแก้ออกจากสำเนาที่คุณแก้ไปแล้ว), `sync-checked` (สิ่งที่กลยุทธ์ sync เห็นครั้งล่าสุด), `kept` (เซิร์ฟเวอร์ที่บัญชีเก็บไว้ตอนเลิกใช้ MCP ร่วมกัน) และข้อมูลสำรองของ `.claude.json`

มีกลยุทธ์ให้เลือกสองแบบ ตั้งได้ที่ `mcp_strategy` ใน `~/.config/ccam/config.toml` ค่าเริ่มต้นคือกลยุทธ์แบบแฟล็ก:

<!-- motion:mcp-flag -->

1. ccam หากลุ่ม MCP ของบัญชี แล้วใช้ `stat` ครั้งเดียวตรวจว่า `mcp.json` ของกลุ่มมีอยู่จริง โดยไม่แยกวิเคราะห์ไฟล์
2. ccam ใส่ `--mcp-config=<path>` ไว้ถัดจาก `claude` ทันที ก่อนอาร์กิวเมนต์ของคุณ ถ้าคุณใส่ `--mcp-config` หรือ `--strict-mcp-config` เอง ตัวเลือกเหล่านั้นจึงยังมีผลทับอีกชั้นหนึ่ง
3. ccam ตรวจว่า `.claude.json` ของบัญชีเปลี่ยนไปตั้งแต่การเริ่มครั้งก่อนหรือไม่ และจะแยกวิเคราะห์เซิร์ฟเวอร์ในไฟล์ก็ต่อเมื่อไฟล์เปลี่ยนเท่านั้น
4. ccam แทนที่ตัวเองด้วย Claude Code (`exec`)

อาร์กิวเมนต์นี้อยู่ถัดจาก `claude` ทันที ก่อนอาร์กิวเมนต์ของคุณ:

<!-- motion:launch-mcp -->

ccam ส่งพาธเป็นอาร์กิวเมนต์ตัวเดียว คือ `--mcp-config=<path>` ไม่ได้แยกเป็นสองตัว เพราะ `--mcp-config` ของ Claude Code รับได้หลายค่า `claude --mcp-config a.json "prompt"` จะอ่านพรอมต์เป็นไฟล์การตั้งค่าไฟล์ที่สอง แล้วล้มเหลวด้วย `MCP config file not found` รูปแบบอาร์กิวเมนต์ตัวเดียวช่วยเลี่ยงปัญหานี้ พรอมต์หรือคำสั่งย่อยที่ตามหลังจึงทำงานได้ ccam อ่านคำสั่งย่อยของ Claude Code จากอาร์กิวเมนต์แบบเดียวกับที่ Claude Code อ่าน คือข้ามตัวเลือกไปพร้อมค่าของตัวเลือกนั้น และจะไม่ใส่แฟล็กนี้ให้คำสั่งที่ Claude Code ไม่รับ ได้แก่ `remote-control` หรือ `rc` (ดูด้านล่าง) คำสั่งของเซสชันเบื้องหลังที่อยู่เป็นตัวแรก (`attach`, `logs`, `stop`, `kill`, `respawn`, `rm`) และ `ccam work mcp list`, `get` กับ `remove` สำหรับสามคำสั่งหลังนี้ ccam จะบอกชื่อเซิร์ฟเวอร์ของกลุ่มทาง standard error แทน:

```console
ccam: `claude mcp list` sees only account work's own MCP servers; its sessions also load group default's: ctx, fs
      See all of them with `ccam mcp list`; change the group's with `ccam mcp add|remove`.
```

คำสั่งย่อยอื่นทุกคำสั่งและทุกเซสชันยังได้แฟล็กนี้ตามปกติ Claude Code โหลดเซิร์ฟเวอร์จาก `--mcp-config` เพิ่มจากเซิร์ฟเวอร์ของบัญชีเอง และถ้าชื่อชนกัน รายการใน `.claude.json` จะชนะ กลยุทธ์แบบแฟล็กจะเขียน `.claude.json` เฉพาะสำหรับ Remote Control ตอนที่บัญชีเลิกใช้ MCP ร่วมกันหรือกลับมาใช้ร่วมกันอีกครั้ง ([ด้านล่าง](#leaving-and-joining)) และสำหรับ `ccam mcp import` เท่านั้น

`claude remote-control` (`rc`) ไม่รับ `--mcp-config` และเซสชันของคำสั่งนี้อ่านเซิร์ฟเวอร์จาก `.claude.json` เท่านั้น เมื่อรัน `ccam work rc` ccam จะไม่ใส่แฟล็กนี้ และถ้ารันในเทอร์มินัล ccam จะถามว่าจะคัดลอกเซิร์ฟเวอร์ของกลุ่มลงใน `.claude.json` หรือไม่ โดยสำรองไฟล์ไว้ก่อน แบบเดียวกับที่กลยุทธ์ `sync` ทำ ccam จะถามจนกว่าจะมีสำเนา หลังจากนั้นจะถามอีกเฉพาะเมื่อ `mcp.json` ของกลุ่มเปลี่ยน หรือเซิร์ฟเวอร์ที่คัดลอกไว้หายไป ([Remote Control](/guides/remote-control#what-ccam-does)) เพราะสำเนาแบบนี้ชนะ `--mcp-config` เมื่อชื่อชนกัน คำสั่ง `ccam mcp add`, `add-json`, `remove` และ `import` จึงอัปเดตสำเนาที่บัญชีอื่นในกลุ่มถืออยู่ด้วย:

```console
$ ccam mcp add ctx --url https://mcp.context7.com/mcp
✓ ctx added in group default — applies from the next launch
✓ Updated the copy in account side's .claude.json (made for Remote Control)
```

บรรทัด `✓ Updated` จะแสดงเฉพาะเมื่อมีสำเนาเปลี่ยนไป ccam อัปเดตสำเนาที่ ccam เวอร์ชันเก่าสร้างไว้ด้วยวิธีเดียวกัน รวมถึงสำเนาหลัง `ccam migrate` ด้วย

เซิร์ฟเวอร์ที่เพิ่มในเซสชันด้วย `claude mcp add` จะไปอยู่ใน `.claude.json` ของบัญชีนั้นเท่านั้น โดย `claude mcp add` แบบปกติใช้ขอบเขตแบบ local คือเซิร์ฟเวอร์จะโหลดเฉพาะในบัญชีนั้นและในโฟลเดอร์นั้นโฟลเดอร์เดียว (`-s user` ทำให้บัญชีใช้เซิร์ฟเวอร์ได้ในทุกโฟลเดอร์) ccam มองไม่เห็นตอนที่เรื่องนี้เกิดขึ้น เพราะ Claude Code แทนที่โปรเซสของ ccam ไปแล้ว ccam จึงตรวจตอนเริ่มครั้งถัดไป ไฟล์ `seen` เก็บเวลาแก้ไขของ `.claude.json` และชื่อเซิร์ฟเวอร์ที่รายงานไปแล้ว ถ้าเวลาไม่ตรงกัน ccam จะเทียบชื่อกับกลุ่ม แล้วพิมพ์คำแนะนำครั้งเดียวสำหรับแต่ละเซิร์ฟเวอร์ใหม่โดยไม่รอรับอินพุต ไม่ว่าจะใช้กลยุทธ์ไหน:

```console
ccam: MCP servers that only account work has: pg
      To share them with other accounts: ccam mcp import work pg
ccam: MCP servers that account work has for one folder only (claude mcp add without -s user): notes (/home/me/code/app)
      To share them with other accounts, in every folder: ccam mcp import work notes
```

คำแนะนำนี้ยังบอกชื่อเซิร์ฟเวอร์ของบัญชีที่ชื่อซ้ำกับเซิร์ฟเวอร์ของกลุ่มด้วย เพราะในเซสชันของบัญชีนั้น เซิร์ฟเวอร์ของบัญชีจะชนะ

เมื่อตั้ง `mcp_strategy = "sync"` เซิร์ฟเวอร์จะแสดงใน `claude mcp list` และ `/mcp` เป็นเซิร์ฟเวอร์ระดับผู้ใช้ทั่วไป และ ccam จะเขียนเซิร์ฟเวอร์ลงใน `.claude.json` ของแต่ละบัญชีก่อนเริ่ม:

<!-- motion:mcp-sync -->

1. ccam เทียบเวลาแก้ไขของ `mcp.json` ของกลุ่มกับ `sync-stamp` และเทียบ `.claude.json` ของบัญชีกับที่เห็นครั้งล่าสุด ถ้าไม่มีอะไรเปลี่ยนเลยก็จบแค่นั้น ถ้ามี ccam จะตรวจด้วยว่าเซิร์ฟเวอร์ของกลุ่มยังอยู่ใน `.claude.json` ครบทุกตัว และใส่สำเนาที่หายไปกลับคืน (`put back group default's MCP servers that were gone from account work's .claude.json: ctx`)
2. ขอล็อกของ Claude Code เอง ซึ่งก็คือโฟลเดอร์ `.claude.json.lock` ที่สร้างด้วย `mkdir` ไว้ข้างไฟล์ โดยรอได้นานสุด 2 วินาที และถือว่าล็อกที่เก่ากว่า 10 วินาทีเป็นล็อกค้าง แบบเดียวกับไลบรารีล็อกของ Claude Code
3. บันทึก `.claude.json` ปัจจุบันไว้ใน `backups/` ของโฟลเดอร์สถานะ และเก็บไว้ 5 ชุดล่าสุด
4. ใส่เซิร์ฟเวอร์ทุกตัวของกลุ่มลงใน `mcpServers` ลบเซิร์ฟเวอร์ที่ ccam เคยเขียนไว้แต่กลุ่มไม่มีแล้ว และเขียนไฟล์แบบ atomic โดยคงโหมดเดิมของไฟล์ไว้ ทั้งหมดนี้ทำเฉพาะเมื่อมีอะไรเปลี่ยน ccam จะแก้หรือลบเฉพาะสำเนาที่ตัวเองเขียนและยังไม่มีใครแก้ตั้งแต่นั้น ถ้าบัญชีมีเซิร์ฟเวอร์ของตัวเองที่ชื่อซ้ำกับเซิร์ฟเวอร์ของกลุ่ม ccam จะเก็บเซิร์ฟเวอร์ของบัญชีไว้และแจ้งครั้งเดียวว่า `account work has its own MCP servers fs, so group default's servers with those names are not copied there`
5. บันทึก stamp ใหม่พร้อมแฮชของทุกสำเนา แล้ว Claude Code ก็เริ่มโดยไม่มี `--mcp-config`

ถ้ามีเซสชันของบัญชีกำลังทำงานอยู่ ไม่ว่า Claude Code จะเริ่มด้วยวิธีใด ccam จะข้ามการซิงก์พร้อมข้อความ `ccam: account work is already running, skipping MCP sync` เพราะ Claude Code เขียน `.claude.json` ใหม่ระหว่างทำงาน ถ้าซิงก์ไม่สำเร็จ ccam จะพิมพ์ `ccam: MCP sync failed (launching anyway): …` แล้วเริ่มต่อไปตามปกติ

### การออกจากกลุ่มและการกลับเข้ากลุ่ม

บัญชีที่เลิกใช้ MCP ร่วมกัน (`ccam group leave`, `ccam group set --remove mcp`, `ccam group remove --leave`) จะยังมีเซิร์ฟเวอร์ของกลุ่มอยู่ เพราะแผนจะคัดลอกเซิร์ฟเวอร์ของกลุ่มลงใน `.claude.json` ของบัญชีโดยสำรองไฟล์ไว้ก่อน และเซิร์ฟเวอร์ของบัญชีเองที่ชื่อซ้ำกันก็ยังอยู่ตามเดิม ถ้าใส่ `--fresh` บัญชีจะไม่ได้เซิร์ฟเวอร์ใดเลย และแผนจะบอกรายชื่อเซิร์ฟเวอร์ที่จะไม่โหลดอีกต่อไป เมื่อบัญชีกลับเข้ากลุ่มที่มีเซิร์ฟเวอร์เหล่านั้นอีกครั้ง ccam จะลบสำเนาที่เก็บไว้ซึ่งไม่มีใครแก้ออก การแก้ไขของกลุ่มในภายหลังจึงไปถึงบัญชีนี้ได้

`ccam mcp import` ย้ายเซิร์ฟเวอร์ของบัญชีเข้าไปในกลุ่มของบัญชี:

<!-- motion:mcp-import -->

ccam อ่านเซิร์ฟเวอร์ของบัญชี ทั้งของบัญชีเองและที่มีไว้เฉพาะโฟลเดอร์เดียว แล้วเทียบแต่ละตัวกับเซิร์ฟเวอร์ชื่อเดียวกันในกลุ่ม โดยไม่นับลำดับคีย์และช่องว่าง เซิร์ฟเวอร์ของโฟลเดอร์จะกลายเป็นเซิร์ฟเวอร์ของกลุ่มที่ใช้ได้ทุกโฟลเดอร์ (`notes loaded for one folder of account work only; from the group, every account in it gets them in every folder`) ถ้าชื่อเดียวมีนิยามของโฟลเดอร์ต่างกันสองแบบ ccam จะไม่รับ ส่วนเซิร์ฟเวอร์ของปลั๊กอิน ccam จะไม่เสนอให้ เพราะปลั๊กอินนำเซิร์ฟเวอร์มาเองอยู่แล้ว เซิร์ฟเวอร์ที่กลุ่มยังไม่มี หรือมีอยู่แล้วด้วยนิยามเดียวกัน จะคัดลอกเข้าไป ส่วนตัวที่นิยามต่างกันจะข้ามไป เพราะนิยามของกลุ่มคือสิ่งที่บัญชีอื่นทุกบัญชีใช้อยู่:

```console
Skipped gh: group default already has a different gh (`ccam mcp import work gh --force` replaces it)
✓ Copied to group default: pg
✓ Removed account work's own entries (.claude.json backed up)
```

ถ้าใส่ `--force` ccam จะแทนที่เซิร์ฟเวอร์ของกลุ่ม โดยบันทึก `mcp.json` เดิมไว้ที่ `.ccam-backup/<time>/mcp.json` ในโฟลเดอร์ของกลุ่มก่อน จากนั้นจึงลบรายการที่คัดลอกไปแล้วออกจาก `.claude.json` ของบัญชี ทั้งของบัญชีเองและของโฟลเดอร์ ในการเขียนครั้งเดียว โดยใช้ล็อกเดียวกัน และหลังสำรองไฟล์ไว้ในโฟลเดอร์สถานะ ccam ล็อก `mcp.json` ของกลุ่มไว้ตั้งแต่ตอนอ่านไฟล์จนลบรายการในบัญชีเสร็จ จะได้ไม่มีใครลบเซิร์ฟเวอร์ออกจากกลุ่มในระหว่างนั้น ซึ่งจำเป็นเพราะถ้าชื่อชนกัน รายการของบัญชีจะชนะรายการของกลุ่ม ถ้าใส่ `--keep-local` รายการเดิมจะยังอยู่ใน `.claude.json` ของบัญชี

## ความปลอดภัยและกรณีพิเศษ

- **การลงชื่อเข้าใช้** เซิร์ฟเวอร์ที่ลงชื่อเข้าใช้ด้วย OAuth เก็บโทเค็นไว้ใน `.credentials.json` ของแต่ละบัญชี (`mcpOAuth`) ไม่ได้เก็บไว้ในรายการเซิร์ฟเวอร์ การใช้เซิร์ฟเวอร์ร่วมกันจึงไม่ได้แบ่งการลงชื่อเข้าใช้ไปด้วย ต้องลงชื่อเข้าใช้ด้วย `/mcp` บัญชีละครั้ง ccam ไม่คัดลอกการลงชื่อเข้าใช้เด็ดขาด [`ccam migrate`](/features/migrate) ก็เช่นกัน เพราะ refresh token ที่คัดลอกไปจะทำให้ที่อื่นทุกที่ที่ถือโทเค็นนั้นอยู่หลุดออกจากระบบ [`ccam ext`](/features/ext) และ `ccam doctor` จะบอกชื่อเซิร์ฟเวอร์ที่บัญชีหนึ่งยังไม่ได้ลงชื่อเข้าใช้ ขณะที่อีกบัญชีลงชื่อเข้าใช้แล้ว และ `ccam next --continue` จะบอกว่าบัญชีใหม่ยังขาดเซิร์ฟเวอร์ไหน ส่วนกลุ่มไม่มีทางได้รับไฟล์เข้าสู่ระบบเลย
- **บัญชีที่กำลังทำงาน** `import` คัดลอกเข้ากลุ่มได้ แต่จะไม่แตะรายการของบัญชีที่กำลังทำงานอยู่และแจ้งให้ทราบ ให้รันอีกครั้งหลังเซสชันจบ ส่วนการซิงก์จะข้ามบัญชีที่กำลังทำงาน ทั้งสองแบบตรวจเจอเซสชัน Claude Code ที่เริ่มโดยไม่ผ่าน ccam ด้วย
- **สำเนาสำหรับ Remote Control** ccam ไม่แตะสำเนาของบัญชีที่กำลังทำงาน: `Note: account side is running, so the copy in its .claude.json stays as it was until its next Remote Control launch.` ถ้าตั้ง `mcp_strategy = "sync"` ก็ไม่ต้องอัปเดตอะไร เพราะทุกการเริ่มจะซิงก์อยู่แล้ว
- **ไฟล์เสีย** ถ้า `.claude.json` ไม่ใช่ JSON ที่ถูกต้อง การซิงก์จะไม่แตะไฟล์และรายงานข้อผิดพลาด และถ้าขอล็อกไม่ได้ภายใน 2 วินาที ccam จะรายงาน `could not lock … (Claude Code is writing the file)`
- **บัญชีที่ไม่ได้ใช้ MCP ร่วมกัน** `import` จะไม่ทำงาน และบอกให้นำบัญชีเข้ากลุ่มที่ใช้ MCP ร่วมกันก่อน (`ccam group join <group> side`)
- **ชื่อกลุ่ม** `-g` รับได้เฉพาะชื่อกลุ่ม เพราะชื่อนี้จะกลายเป็นโฟลเดอร์ใต้ `groups/` ชื่ออย่าง `../x` จึงใช้ไม่ได้

## หัวข้อที่เกี่ยวข้อง

- [การใช้ร่วมกันระหว่างบัญชี](/features/share)
- [การคัดลอกการตั้งค่าที่มีอยู่](/features/migrate)
- [ใช้ Remote Control กับ ccam](/guides/remote-control)
- [ข้อมูลอ้างอิงคำสั่ง](/docs/commands)
