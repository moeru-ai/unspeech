`voices.json` holds the system voices of the CosyVoice voice list:
https://help.aliyun.com/zh/model-studio/cosyvoice-voice-list

The page has one table per model (`cosyvoice-v3-flash`, `cosyvoice-v3-plus`, `cosyvoice-v2`).
`cosyvoice-v3.5-flash` and `cosyvoice-v3.5-plus` have no system voices, so they are not listed.

To refresh the file:

1. Download the page HTML.
2. For each `<h2>` model heading, read the rows of the table under it.
   Each row has the scenario (with `rowspan`), the voice info (名称, voice 参数, 特质, 年龄, 语言),
   the feature support (Instruct), the preview `<audio data-src>`, and the regions.
3. Merge rows with the same `voice` id into one entry, and collect its models in `models`.
4. Write the entries in this shape:

```json
{
  "name": "龙安洋",
  "voice": "longanyang",
  "models": ["cosyvoice-v3-flash", "cosyvoice-v3-plus"],
  "scenarios": ["社交陪伴（标杆音色）"],
  "trait": "阳光大男孩",
  "age": "20~30岁",
  "languages": ["中文（普通话）", "英文"],
  "instruct": true,
  "preview_audio_url": "https://help-static-aliyun-doc.aliyuncs.com/...",
  "regions": ["华北2（北京）", "新加坡"]
}
```
