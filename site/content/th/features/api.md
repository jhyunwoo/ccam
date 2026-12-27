---
title: "บัญชี API key"
description: "ccam add --api เพิ่มบัญชี API key สำหรับ API ของ Anthropic หรือเกตเวย์ โดย ccam อ่านคีย์จากตัวแปรหรือคำสั่งทุกครั้งที่เริ่ม และไม่เก็บคีย์ไว้เลย"
updated: 2026-12-27
order: 15
translation: machine
sourceHash: "de43cf98c63b"
---

บัญชี API key เริ่ม Claude Code ด้วย API key แทนการเข้าสู่ระบบด้วยการสมัครสมาชิก Claude คีย์นี้ใช้กับ API ของ Anthropic หรือกับ endpoint ใดก็ได้ที่ใช้รูปแบบ Messages เดียวกัน เช่น เกตเวย์ LiteLLM หรือ OpenRouter ccam ไม่เก็บคีย์ไว้ แต่จะอ่านคีย์ใหม่ทุกครั้งที่บัญชีเริ่มทำงาน จากตัวแปรสภาพแวดล้อมหรือจากคำสั่ง เช่น โปรแกรมจัดการรหัสผ่าน แล้วส่งให้เฉพาะโปรเซส Claude Code ตัวนั้น

## วิธีใช้

```sh
ccam add api --api --key-from env:ANTHROPIC_KEY_WORK
ccam add gw --api --base-url https://llm.example.com --auth bearer \
  --model claude-sonnet-5-5 --key-from 'command:pass show llm/gateway-key'
ccam add mac --api --key-from 'command:security find-generic-password -s anthropic-api -w'
ccam gw -p "summarise the open issues"
ccam list
```

```console
$ ccam list
   #  Name      Shortcut  Email                   Groups   Last used
*  1  personal  -         me@example.com          default  2h ago
   2  gw        -         (API: llm.example.com)  default  -
```

บัญชี API key เข้ากลุ่มได้เหมือนบัญชีอื่น (โดยค่าเริ่มต้นจะอยู่ในกลุ่ม `default` ซึ่งใช้การตั้งค่า `CLAUDE.md` ส่วนขยาย และเซิร์ฟเวอร์ MCP ร่วมกัน) และใช้กับคำสั่งลัด `ccam folder` และ `ccam ext` ได้ตามปกติ

## ตัวเลือก

| ตัวเลือก | หน้าที่ | ค่าเริ่มต้น |
| --- | --- | --- |
| `--api` | เพิ่มบัญชี API key แทนการเข้าสู่ระบบ | ปิด |
| `--key-from env:NAME` | อ่านคีย์จากตัวแปรสภาพแวดล้อม `NAME` | |
| `--key-from command:COMMAND` | รัน `COMMAND` (ด้วย `sh -c` ส่วนบน Windows จะรันตามที่พิมพ์ไว้ใน `cmd /d /s /c "…"` โดยคงเครื่องหมายคำพูดไว้) แล้วใช้บรรทัดแรกที่คำสั่งพิมพ์ออกมา | |
| `--base-url <url>` | endpoint ที่จะใช้ (`ANTHROPIC_BASE_URL`) | API ของ Anthropic |
| `--auth api-key\|bearer` | ส่งคีย์เป็น `ANTHROPIC_API_KEY` (`x-api-key`) หรือเป็น `ANTHROPIC_AUTH_TOKEN` (`Authorization: Bearer` ซึ่งเกตเวย์ส่วนใหญ่ต้องการ) | `api-key` |
| `--model <model>` | โมเดลที่จะใช้ (`ANTHROPIC_MODEL`) | ค่าเริ่มต้นของ Claude Code |

การตั้งค่าเหล่านี้เก็บไว้ใน `config.toml`:

```toml
[[profile]]
name = 'gw'
slot = 2

[profile.api]
base_url = 'https://llm.example.com'
key_from = 'command:pass show llm/gateway-key'
auth = 'bearer'
model = 'claude-sonnet-5-5'
```

## วิธีการทำงาน

ทุกครั้งที่เริ่มบัญชีนี้ หลังการตรวจตามปกติและก่อนที่ Claude Code จะเริ่ม ccam จะ:

1. อ่านคีย์ ถ้าเป็น `env:` จะอ่านจากสภาพแวดล้อม ถ้าเป็น `command:` จะรันคำสั่งโดยรอไม่เกิน 30 วินาที คำสั่งถามรหัสผ่านทางเทอร์มินัลได้ และเอาต์พุตข้อผิดพลาดของคำสั่งก็จะแสดงในเทอร์มินัลด้วย ถ้าได้คีย์ว่างมา ccam จะหยุดการเริ่มพร้อมข้อความบอกว่าควรจะได้คีย์มาจากที่ไหน
2. ลบตัวแปรที่สืบทอดมาทุกตัวที่กำหนดวิธีเข้าสู่ระบบของ Claude Code หรือกำหนดผู้ให้บริการที่ใช้:
   - คีย์และโทเค็น: `ANTHROPIC_API_KEY`, `ANTHROPIC_AUTH_TOKEN`, `CLAUDE_CODE_OAUTH_TOKEN`, `CLAUDE_CODE_OAUTH_TOKEN_FILE_DESCRIPTOR`, `CLAUDE_CODE_API_KEY_FILE_DESCRIPTOR`
   - endpoint: `ANTHROPIC_BASE_URL`, `ANTHROPIC_UNIX_SOCKET`, `ANTHROPIC_MODEL`
   - ตัวสลับผู้ให้บริการ: `CLAUDE_CODE_USE_BEDROCK`, `CLAUDE_CODE_USE_VERTEX`, `CLAUDE_CODE_USE_FOUNDRY`, `CLAUDE_CODE_USE_ANTHROPIC_AWS`, `CLAUDE_CODE_USE_ANTHROPIC_GOOGLE_CLOUD`, `CLAUDE_CODE_USE_MANTLE`, `CLAUDE_CODE_USE_GATEWAY`

   คีย์ที่คุณตั้งไว้ในเชลล์เพื่อใช้กับงานอื่นจึงไม่หลุดมาถึงบัญชีนี้ และการเข้าสู่ระบบด้วยการสมัครสมาชิกก็แซงขึ้นมาใช้ก่อนคีย์ของบัญชีไม่ได้
3. ตั้ง `ANTHROPIC_BASE_URL` และ `ANTHROPIC_MODEL` ถ้ากำหนดไว้ และตั้งคีย์เป็น `ANTHROPIC_API_KEY` หรือ `ANTHROPIC_AUTH_TOKEN`

บัญชีที่เข้าสู่ระบบด้วยการสมัครสมาชิกยังได้สภาพแวดล้อมที่สืบทอดมาครบเหมือนเดิม ในเซสชันแบบโต้ตอบ Claude Code อาจถามหนึ่งครั้งว่าจะใช้คีย์ที่เจอในสภาพแวดล้อมหรือไม่

## บัญชี setup-token

`claude setup-token` พิมพ์โทเค็นอายุยาวของการสมัครสมาชิก Claude สำหรับเครื่องที่เข้าสู่ระบบด้วยเบราว์เซอร์ไม่ได้ ccam เริ่มบัญชีด้วยโทเค็นแบบนี้ได้:

```sh
ccam add ci --token-from env:CLAUDE_TOKEN_CI
ccam add ci --token-from 'command:pass show claude/ci'
```

เช่นเดียวกับ API key ccam ไม่เก็บโทเค็นไว้ แต่อ่านทุกครั้งที่เริ่ม แล้วส่งให้ Claude Code ตัวนั้นเป็น `CLAUDE_CODE_OAUTH_TOKEN` หลังลบตัวแปรที่สืบทอดมาชุดเดียวกัน

- endpoint การใช้งานไม่ตอบโทเค็นแบบนี้ `ccam usage` จึงแสดงสิ่งที่ Claude Code รายงานในแถบสถานะหรือตอนถึงขีดจำกัด และแสดง `usage not known yet` จนกว่าจะมีข้อมูล
- การเลือกอัตโนมัติจะนับบัญชีนี้ก็ต่อเมื่อรู้การใช้งานช่วง 5 ชั่วโมงของบัญชี และใช้ `--cross-org` หรือ `cross_org = true` เท่านั้น เพราะ ccam บอกไม่ได้ว่าโทเค็นเป็นของการสมัครสมาชิกของใคร ส่วน `auto_switch` ไม่ย้ายเซสชันมายังบัญชีนี้หรือออกจากบัญชีนี้เลย

## ความปลอดภัยและกรณีพิเศษ

- ccam ไม่เขียนคีย์ลงใน `config.toml` แคช หรือไฟล์ log เลย และ `ccam --dry-run gw` ก็ไม่อ่านคีย์ เพราะการทดลองรันจะไม่รันแหล่งที่เป็น `command:` แต่จะแสดง endpoint โมเดล และที่มาของคีย์แทน:

  ```console
  $ ccam --dry-run gw -p hi
  CLAUDE_CONFIG_DIR=/home/me/.local/share/ccam/profiles/gw CCAM_PROFILE=gw ANTHROPIC_BASE_URL=https://llm.example.com ANTHROPIC_MODEL=claude-sonnet-5-5 ANTHROPIC_AUTH_TOKEN="$(pass show llm/gateway-key | head -n 1)" /home/me/.local/bin/claude -p hi
  ```

  ตัวแปรที่สืบทอดมาซึ่งการเริ่มจะลบทิ้ง จะแสดงเป็น `env -u <name>` ไว้หน้าสุดของคำสั่ง ถ้าแหล่งเป็น `env:` และตัวแปรนั้นว่าง การทดลองรันก็จะล้มเหลวเหมือนการเริ่มจริง
- `ccam add --api` ตรวจแหล่ง `env:` ทันทีและเตือนถ้าตัวแปรว่าง ส่วนแหล่ง `command:` จะยังไม่รันจนกว่าจะเริ่มบัญชี
- `ccam login` และ `ccam logout` ใช้กับบัญชี API key ไม่ได้ เพราะบัญชีแบบนี้ไม่มีการเข้าสู่ระบบ ส่วน `ccam doctor` จะแสดง endpoint และแหล่งของคีย์ และเตือนเมื่อตัวแปรของ `env:` ว่าง
- `ccam usage` แสดงบัญชีนี้เป็น `no limits (API)` และ `ccam next --auto`, `--fallback` และ `ccam pick` จะเลือกจากบัญชีแบบสมัครสมาชิกเท่านั้น เพราะ API key ไม่มีขีดจำกัด 5 ชั่วโมงหรือรายสัปดาห์ให้เทียบกัน
- ถ้า `settings.json` ที่ใช้ร่วมกันมีบล็อก `env` หรือ `apiKeyHelper` ค่านั้นจะมีผลกับทุกบัญชีในกลุ่ม รวมถึงบัญชี API key ด้วย อย่าใส่การตั้งค่าผู้ให้บริการไว้ในการตั้งค่าที่ใช้ร่วมกัน หรือย้ายบัญชี API key ไปอยู่ในกลุ่มที่ไม่ได้ใช้ `settings` ร่วมกัน
- คีย์หรือโทเค็นอยู่กับบัญชีของมันเท่านั้น ถ้าคุณเริ่มบัญชีอื่นจากในเซสชันของบัญชีนี้ ccam จะไม่ส่งต่อให้

## หัวข้อที่เกี่ยวข้อง

- [การเพิ่มบัญชี](/features/accounts)
- [การสลับบัญชี](/features/launch)
- [ข้อมูลอ้างอิงคำสั่ง](/docs/commands)
