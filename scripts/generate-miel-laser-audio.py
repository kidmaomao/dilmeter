"""Regenerate built-in Miel ray variant cues with the optional development edge-tts environment."""
import asyncio
from pathlib import Path
import edge_tts

async def main():
    root = Path(__file__).resolve().parents[1]
    for hits, text in [(1, '黄光，躲避一次'), (2, '蓝光，连续躲避两次')]:
        output = root / 'cn-rt/front/public/audio' / f'boss-miel-laser-{hits}.mp3'
        await edge_tts.Communicate(text=text, voice='zh-CN-XiaoxiaoNeural', rate='+10%').save(str(output))
        data = output.read_bytes()
        if len(data) < 1024: raise RuntimeError('incomplete audio')
        (root / 'ot/front/public/audio' / output.name).write_bytes(data)
        print(output.name, len(data))

if __name__ == '__main__': asyncio.run(main())
