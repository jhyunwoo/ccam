---
title: "การสลับบัญชีอัตโนมัติ"
description: "เมื่อเปิด auto_switch ไว้ ccam จะย้ายเซสชัน Claude Code ที่หยุดเพราะถึงขีดจำกัดการใช้งานไปยังบัญชีอื่นของคุณที่ยังเหลือโควตา แล้วสนทนาต่อที่บัญชีนั้น"
updated: 2026-12-23
order: 5
translation: machine
sourceHash: "f66755ece864"
---

ถ้าตั้ง `auto_switch = true` ไว้ (Linux และ macOS) เมื่อ Claude Code หยุดเซสชันเพราะถึงขีดจำกัดการใช้งาน ccam จะย้ายเซสชันไปยังบัญชีอื่นให้เอง และการสนทนาจะไปต่อที่บัญชีนั้นโดยคุณไม่ต้องสั่งอะไรเลย ความสามารถนี้ปิดไว้เป็นค่าเริ่มต้นและยังเป็นแบบทดลอง และการเปิดใช้อาจละเมิดข้อกำหนดของแพ็กเกจที่คุณใช้ ([ดูด้านล่าง](#anthropic-s-terms)) ถ้าไม่เปิด คุณก็สลับบัญชีเองได้ด้วย `ccam next --continue` หรือ `/ccam:switch` ([ทำงานต่อเมื่อถึงขีดจำกัด](/features/next))

```console
ccam: personal hit its 5-hour limit; continuing this conversation as side
→ personal → side
  continuing "Fix the flaky tests" (about 182k tokens); prompt caches are not shared between organizations, so the first reply reads it all again; side does not share personal's history, so Claude Code copies it into side
```

**ที่นั่ง (seat) ของ Team และ Enterprise** บนที่นั่งเหล่านี้ `auto_switch` จะย้ายงานของคุณไปยังที่นั่งอื่นในองค์กรเดียวกัน ซึ่งอาจละเมิดข้อกำหนดของ Anthropic โปรดอ่าน[คำถามที่พบบ่อย](/docs/faq#am-i-allowed-to-use-several-claude-code-accounts) และสอบถามองค์กรของคุณและ Anthropic ก่อนจะพึ่งความสามารถนี้

## วิธีเปิดใช้

1. เปิด[ปลั๊กอิน ccam](/docs/install#claude-code-plugin)ในทุกบัญชี และใช้ Claude Code 2.1.214 ขึ้นไป ซึ่งส่ง ID ของโปรเซสให้ hook ของปลั๊กอิน (`CLAUDE_PID`)
2. ใน[แดชบอร์ด](/features/dashboard) ให้เปิดแท็บ Settings เลือก `auto_switch` กด `Enter` แล้วยืนยัน หรือเพิ่มการตั้งค่านี้เองไว้ส่วนบนสุดของ `config.toml` เหนือ `[[group]]`, `[[profile]]` หรือ `[[folder]]` ตัวแรก:

   ```toml
   # ~/.config/ccam/config.toml
   auto_switch = true   # Linux and macOS; turns the relay on too
   ```

3. เริ่มเซสชันใหม่ผ่าน ccam ด้วย `ccam <name>` คำสั่งลัด หรือแดชบอร์ด การตั้ง `auto_switch` จะเปิด[การส่งต่อ (relay)](/features/next#relay)ไปด้วย ccam จึงทำงานอยู่คู่กับเซสชันแบบโต้ตอบแต่ละเซสชัน โดยไม่แทนที่ตัวเองด้วย Claude Code วิธีนี้ต้องมีโปรเซส ccam รออยู่หนึ่งตัวต่อเซสชัน
4. รัน `ccam doctor` ขณะที่ `auto_switch` เปิดอยู่ คำสั่งนี้จะเตือนเรื่องบัญชีที่ไม่มีปลั๊กอิน ccam และ Claude Code เวอร์ชันที่เก่ากว่า 2.1.214 และสำหรับที่นั่งจะย้ำกฎเรื่องที่นั่งของ Anthropic ([การตรวจ](/features/doctor))

บน Windows ccam จะไม่สนใจการตั้งค่านี้ และ `ccam doctor` จะแจ้งไว้ แต่ถ้าตั้ง `relay = true` ไว้ `/ccam:switch` ตามด้วย `/exit` ก็ยังย้ายการสนทนาไปยังบัญชีอื่นได้

## เกิดอะไรขึ้นเมื่อถึงขีดจำกัด

1. Claude Code หยุดรอบการตอบเพราะถึงขีดจำกัดการใช้งาน hook ของปลั๊กอินจะเลือกบัญชีอื่นที่ยังเหลือโควตา แล้วปิด Claude Code
2. ccam ที่ทำงานอยู่คู่กับเซสชันจะแสดงการแจ้งเตือนบนเดสก์ท็อปในเทอร์มินัลที่รองรับ เช่น `ccam: personal hit its 5-hour limit (resets 3:29am). Moving this conversation to side (12% of its 5 hours used, the least).`
3. ccam พิมพ์บรรทัดแรกของตัวอย่างด้านบน แล้วรัน `ccam next --continue` ให้เซสชันนั้นด้วยบัญชีที่เลือก คำสั่งนี้จะพิมพ์อีกสองบรรทัดที่เหลือ และเริ่ม Claude Code พร้อมตัวเลือก โหมดสิทธิ์ ระดับ effort และเอเจนต์ของเซสชัน แบบเดียวกับที่การส่งต่อทำ
4. เซสชันใหม่เริ่มด้วยข้อความตายตัว ซึ่งเป็นข้อความเดียวที่การย้ายส่งไปแทนคุณ (การย้ายหลัง `/ccam:switch` ไม่ส่งอะไรเลย):

```text
Your usage limit was reached and ccam moved this conversation to another account. Continue the task you were working on when the limit was reached; do not repeat work that is already complete.
```

ถ้าเป็น subagent ที่ถึงขีดจำกัด ข้อความจะเป็นแบบนี้แทน เพราะ subagent, workflow และคำสั่งเบื้องหลังได้หยุดไปพร้อมกับเซสชันเดิมแล้ว:

```text
A subagent hit your usage limit and ccam moved this conversation to another account. The subagents, workflows and background commands that were running then have stopped, and their results may be missing: run again what the task still needs, then continue it; do not repeat work that is already complete.
```

ถ้าบัญชีใหม่ถึงขีดจำกัดอีก ก็จะเกิดแบบเดียวกันที่บัญชีนั้น บันทึกขีดจำกัดช่วยกันไม่ให้การย้ายต่อกันเป็นทอด ๆ วนกลับไปยังบัญชีที่ยังไม่รีเซ็ต เมื่อทุกบัญชีเต็ม เซสชันจึงอยู่ที่บัญชีสุดท้าย

ถ้าต้องการหยุดการย้ายที่เริ่มไปแล้ว ให้กด Ctrl+C ระหว่างที่ Claude Code กำลังปิด: ``ccam: switch cancelled. Run `ccam next --continue` later to continue the conversation.``

## ccam ย้ายเซสชันเมื่อไร

ccam จะย้ายเซสชันก็ต่อเมื่อเงื่อนไขต่อไปนี้เป็นจริงทุกข้อ:

1. ccam เป็นผู้เริ่มเซสชันในเทอร์มินัลโดยไม่มี [`--no-auto-switch`](#keep-one-session-on-its-account) และทำงานอยู่คู่กับเซสชันนั้น ข้อนี้เป็นจริงสำหรับเซสชันแบบโต้ตอบที่คุณเริ่มหลังเปิด `auto_switch` แล้ว เซสชันที่เริ่มก่อนหน้านั้น หรือเริ่มภายใต้ ccam เวอร์ชันเก่า จะได้การแจ้งเตือนที่ลงท้ายด้วย ``This session started before auto_switch was on or under an older ccam, so ccam cannot move it: type /exit, then run `ccam next --continue`.`` ส่วนเซสชันที่ไม่มีคนดูแล (การรัน `-p` และเซสชันเบื้องหลัง) `claude remote-control` และ Claude Code ที่เริ่มโดยไม่ผ่าน ccam นั้น ccam จะไม่ย้ายเลย
2. บัญชีเปิดปลั๊กอิน ccam ไว้ และใช้ Claude Code 2.1.214 ขึ้นไป
3. Claude Code เขียนคำขอที่ถูกปฏิเสธลงในการสนทนา พร้อมเวลาที่จะรีเซ็ต สำหรับขีดจำกัด 5 ชั่วโมง รายสัปดาห์ Opus, Sonnet หรือ Fable ของบัญชีนั้น
   - เมื่อโมเดล Fable ใช้โควตารายสัปดาห์หมดแล้ว Claude Code จะแจ้งว่า `You've hit your Fable limit` หรือ `You're out of usage credits` และคำขอที่ถูกปฏิเสธจะระบุช่วงรายสัปดาห์ของ Fable กรณีนี้คือขีดจำกัด Fable และบัญชีถัดไปต้องยังเหลือโควตาในช่วงรายสัปดาห์ของ Fable ของตัวเอง
   - ขีดจำกัดการใช้จ่าย เครดิตการใช้งานที่หมดในคำขออื่น การหยุดที่องค์กรสั่ง การหน่วงจากเซิร์ฟเวอร์ และ rate limit ของ API key จะไม่ทำให้ย้ายเซสชันเลย
   - ขีดจำกัดของ subagent หรือเอเจนต์ของ workflow ก็นับด้วย แม้การสนทนาหลักจะแค่รอเอเจนต์นั้นอยู่ก็ตาม ถ้าเป็นขีดจำกัดรายสัปดาห์ของ Opus, Sonnet หรือ Fable เซสชันจะย้ายก็ต่อเมื่อตัวการสนทนาเองใช้โมเดลนั้นอยู่
4. ccam รู้ว่าบัญชีใช้แพ็กเกจอะไร โดยดูจาก `.claude.json` ของบัญชี หรือจากที่ `ccam login` บันทึกไว้ ถ้าไม่รู้ การแจ้งเตือนจะลงท้ายด้วย `ccam does not know personal's plan, so auto_switch leaves this session.`
5. เซสชันไม่ได้เชื่อมต่อกับ Remote Control ถ้าเปลี่ยนเป็นบัญชีอื่น เซสชันจะไม่เชื่อมกลับไปยังแอปที่คุณใช้ควบคุมอยู่ เซสชันที่เชื่อมต่ออยู่จึงอยู่ที่เดิม และการแจ้งเตือนจะบอกไว้
6. ขีดจำกัดจะรีเซ็ตในอีกมากกว่า 15 นาที ถ้ารอน้อยกว่านั้น ccam จะปล่อยเซสชันไว้ให้ Claude Code จัดการ: `ccam: personal hit its 5-hour limit, which resets in 9m; ccam leaves this session to wait for it.`
7. คุณยังไม่ได้พิมพ์พรอมต์ใดหลังถึงขีดจำกัด
8. มีบัญชีอื่นที่ยังเหลือโควตา ([ดูด้านล่าง](#which-account-it-moves-to))

## ย้ายไปบัญชีไหน

ccam เลือกแบบเดียวกับ [`ccam next --auto`](/docs/account-selection#choosing-by-usage) โดยใช้ `auto_max_usage`, `auto_strategy` และโมเดลของการสนทนา จากบัญชีประเภทเดียวกับบัญชีที่คุณย้ายออก คือที่นั่งอื่นในองค์กร Team หรือ Enterprise เดียวกัน หรือแพ็กเกจส่วนตัวอื่น (Pro หรือ Max) `cross_org` และ `--cross-org` ไม่มีผลในกรณีนี้ นอกจากนั้นบัญชีปลายทางยังต้องเข้าสู่ระบบด้วยข้อมูลเข้าสู่ระบบที่ Claude Code ต่ออายุได้ มีแพ็กเกจที่ ccam รู้จัก ปิดเครดิตการใช้งานไว้ เคยเชื่อถือ (trust) โฟลเดอร์นี้ใน Claude Code แล้ว และถ้าการสนทนาทำงานเป็นเอเจนต์ ก็ต้องใช้เอเจนต์นั้นร่วมกันด้วย [ccam เลือกบัญชีอย่างไร](/docs/account-selection#when-auto-switch-chooses) มีรายการเงื่อนไขทั้งหมด

ช่วงที่มี[บันทึกขีดจำกัด](/features/usage#the-limit-record)จะนับว่าเต็ม และบัญชีที่เซสชันอื่นเพิ่งย้ายไปภายใน 2 นาทีที่ผ่านมาจะอยู่ท้ายบัญชีอื่น

## เมื่อ ccam ไม่ย้ายเซสชัน

ถ้าไม่มีบัญชีอื่นที่เหลือโควตา ccam จะไม่ย้ายอะไรทั้งนั้น และ Claude Code จะจัดการขีดจำกัดตามปกติ คือรออยู่ในเซสชันหรือเสนอตัวเลือกของตัวเอง การแจ้งเตือนจะบอกว่าบัญชีไหนจะว่างก่อน เช่น `ccam: personal hit its 5-hour limit (resets 3:29am). None of your other personal plans has room now; side frees up first, at 12:30am. Claude Code waits for personal here; /ccam:switch side after 12:30am moves it sooner.` สำหรับที่นั่งจะแจ้งว่า `None of your other accounts in Acme has room now`

ถ้าเงื่อนไขท้าย ๆ ของบัญชีปลายทางในหัวข้อก่อนหน้าตัดบัญชีที่เหลือโควตาออกไปทั้งหมด การแจ้งเตือนจะบอกชื่อบัญชีและเหตุผล:

- `side has not trusted this folder yet, so the conversation was not moved there. Open the folder once as side to allow it.`
- `side has room but its usage credits are on, so auto_switch did not move the conversation there; /ccam:switch side moves it.`
- `This conversation runs as agent "reviewer", and side does not share personal's agents, plugins and settings, so auto_switch did not move it there.`

hook รู้ว่าการสนทนาทำงานเป็นเอเจนต์จากการตั้งค่า `agent` หรือจากแถวที่ระบุชื่อเอเจนต์ ซึ่ง Claude Code เขียนลงในการสนทนาเป็นระยะ ๆ และตอนเซสชันจบ ถ้าจนถึงตอนนั้นมีแค่ `--agent` ของเซสชันที่ระบุเอเจนต์ไว้ และบัญชีที่เลือกไม่ได้ใช้เอเจนต์ร่วมกัน `ccam next --continue` จะไม่เริ่มอะไรและเก็บบันทึกส่งต่อไว้ แล้วการแจ้งเตือนบนเดสก์ท็อปครั้งที่สองจะแจ้งว่า ``ccam: this conversation runs as agent "reviewer", and side does not share personal's agents, plugins and settings, so ccam did not move it there.`` และข้อผิดพลาดทาง standard error จะบอกเพิ่มว่า ``Its note stays: `ccam next --continue` continues it later, and `ccam personal --resume <session id>` continues it as personal after the reset``

## ให้เซสชันหนึ่งอยู่กับบัญชีเดิม

การย้ายจะเริ่ม Claude Code ใหม่ เอเจนต์และ workflow ที่กำลังทำงานอยู่ในตอนนั้นจะหยุด สำหรับงานที่ต้องอยู่ในเซสชันเดียวบนบัญชีเดียว เช่น การสแกนความปลอดภัยที่ใช้เวลานาน ให้เริ่มเซสชันด้วย `--no-auto-switch`:

```sh
ccam --no-auto-switch work
ccam run --no-auto-switch work --resume
```

ตัวเลือกนี้ต้องอยู่หน้าชื่อบัญชี คำสั่งลัดอย่าง `ccwork` จึงรับตัวเลือกนี้ไม่ได้ ให้ใช้ `ccam --no-auto-switch work` แทน ตัวเลือกนี้มีผลกับเซสชันนั้นเท่านั้น ส่วน `auto_switch` ยังเปิดอยู่สำหรับเซสชันอื่น คุณเพิ่มตัวเลือกนี้ให้เซสชันที่ทำงานอยู่แล้วไม่ได้ ให้พิมพ์ `/exit` แล้วกลับเข้าการสนทนาเดิมด้วยคำสั่งที่สอง

เมื่อถึงขีดจำกัดการใช้งาน เซสชันจะอยู่ที่เดิม และการแจ้งเตือนจะบอกไว้ว่า `ccam: work hit its 5-hour limit (resets 3:45pm). This session was started with --no-auto-switch, so it stays on work.` จากนั้น Claude Code จะจัดการขีดจำกัดเอง ตั้งแต่เวอร์ชัน 2.1.234 จะรออยู่ในเซสชันและทำงานต่อหลังขีดจำกัด 5 ชั่วโมงรีเซ็ต เว้นแต่เซสชันเชื่อมต่อกับ Remote Control อยู่ ในกรณีนั้นให้ส่งพรอมต์หลังการรีเซ็ต ccam บันทึกขีดจำกัดตามปกติ การเลือกอัตโนมัติจึงข้ามบัญชีนี้ไปจนกว่าจะถึงตอนนั้น

คุณยังย้ายการสนทนาเองได้ด้วย `/ccam:switch` หรือ `ccam next --continue` หลัง `/ccam:switch` การส่งต่อ (relay) จะเริ่มเซสชันบนบัญชีใหม่ด้วย `--no-auto-switch` เช่นกัน ส่วน `ccam next --continue` จะเริ่มโดยไม่มีตัวเลือกนี้ ใช้ `--no-auto-switch` ร่วมกับ `--fallback` ไม่ได้

## สิ่งที่ต้องแลกเมื่อย้าย

- Claude Code จะเริ่มใหม่ ซึ่งใช้เวลาไม่กี่วินาที
- เชลล์เบื้องหลัง dev server และเอเจนต์ที่ Claude เริ่มไว้จะหยุดไปพร้อมกับเซสชันเดิม
- บัญชีใหม่ต้องอ่านการสนทนาทั้งหมดอีกครั้งตอนตอบครั้งแรก เหมือนกับ [`ccam next --continue`](/features/next#continue) และ ccam จะบอกขนาดของการสนทนาไว้ การย้ายไม่ใช้ [`--brief`](/features/next#brief) เลย

## สิ่งที่ไม่ทำเด็ดขาด

`auto_switch` ไม่สลับบัญชีก่อนที่ Claude Code จะรายงานว่าถึงขีดจำกัด ไม่คอยเฝ้าดูการใช้งานของคุณอยู่เบื้องหลัง และไม่คัดลอก ต่ออายุ หรือส่งต่อข้อมูลเข้าสู่ระบบเด็ดขาด

## ข้อกำหนดของ Anthropic

บนที่นั่งของ Team และ Enterprise นั้น `auto_switch` จะย้ายงานของคุณไปยังที่นั่งอื่นในองค์กรเดียวกัน ศูนย์ช่วยเหลือของ Anthropic ระบุว่า "Each seat on a Team plan is assigned to one named individual, and only that person may use it" (ที่นั่งแต่ละที่ในแพ็กเกจ Team กำหนดให้บุคคลที่ระบุชื่อไว้เพียงคนเดียว และมีเพียงบุคคลนั้นที่ใช้ได้) และ "Users can't route their work through another user's account to use that user's remaining usage" (ผู้ใช้ส่งงานของตนผ่านบัญชีของผู้ใช้คนอื่นเพื่อใช้ปริมาณการใช้งานที่เหลืออยู่ของผู้ใช้คนนั้นไม่ได้) ([แพ็กเกจ Team](https://support.claude.com/en/articles/12004354-purchase-and-manage-seats-on-team-plans#h_b8a7d07129) ส่วน[แพ็กเกจ Enterprise](https://support.claude.com/en/articles/13393991-purchase-and-manage-seats-on-enterprise-plans#h_fa6b9cade0)ก็เช่นเดียวกัน)

สำหรับแพ็กเกจส่วนตัว (Pro, Max) ข้อกำหนดของ Anthropic ไม่ได้บอกว่าบัญชีของคุณเองรับช่วงต่อกันโดยอัตโนมัติเมื่อถึงขีดจำกัดได้หรือไม่ [Consumer Terms](https://www.anthropic.com/legal/consumer-terms) ห้ามเข้าถึงบริการ "through automated or non-human means, whether through a bot, script, or otherwise" (ด้วยวิธีอัตโนมัติหรือวิธีที่ไม่ใช่มนุษย์ ไม่ว่าจะผ่านบอต สคริปต์ หรือวิธีอื่น) เว้นแต่ Anthropic จะอนุญาตไว้อย่างชัดแจ้ง และการย้ายแต่ละครั้งจะส่งข้อความตายตัวข้อความใดข้อความหนึ่งข้างต้นแทนคุณ ส่วน [Usage Policy](https://www.anthropic.com/legal/aup) ซึ่งมีผลตั้งแต่วันที่ 12 พฤศจิกายน 2026 ระบุ "Intentionally bypass or interfere with capabilities, restrictions, or guardrails established within our products" (จงใจหลบเลี่ยงหรือแทรกแซงความสามารถ ข้อจำกัด หรือมาตรการป้องกันที่กำหนดไว้ในผลิตภัณฑ์ของเรา) ไว้ในสิ่งที่ห้ามทำ

ccam ไม่ได้อ้างว่า `auto_switch` เป็นไปตามข้อกำหนดเหล่านี้ จะเปิดใช้หรือไม่เป็นการตัดสินใจของคุณ และความเสี่ยงก็เป็นของคุณเช่นกัน Anthropic อาจระงับบัญชี หรือระงับการเข้าถึงขององค์กร Team หรือ Enterprise ได้ ถ้าเห็นว่ามีการละเมิดข้อกำหนด

## หัวข้อที่เกี่ยวข้อง

- [ทำงานต่อเมื่อถึงขีดจำกัด](/features/next)
- [ccam เลือกบัญชีอย่างไร](/docs/account-selection)
- [การใช้งานของทุกบัญชี](/features/usage)
- [การตรวจสอบและซ่อมแซม](/features/doctor)
