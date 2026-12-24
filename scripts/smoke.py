"""End-to-end check using a real pseudo-terminal on Linux or macOS."""
import fcntl
import os
import pty
import re
import select
import struct
import subprocess
import sys
import termios
import time

def check(*args, silent=False, interrupt=False):
    master, slave = pty.openpty()
    fcntl.ioctl(slave, termios.TIOCSWINSZ, struct.pack("HHHH",24,80,0,0))
    start = time.monotonic()
    with subprocess.Popen([sys.argv[1], *args], stdout=slave,
                          env=dict(os.environ, TERM='xterm-256color')) as proc:
        buf = bytearray()
        if silent:
            assert not select.select([master], [], [], 0.25)[0], 'early output'
        while True:
            if time.monotonic() - start > 5:
                proc.kill()
                raise TimeoutError()
            if select.select([master], [], [], 0.05)[0]:
                buf.extend(os.read(master, 65536))
                if interrupt:
                    proc.terminate()
                    interrupt = False
            elif proc.poll() is not None:
                break
        assert b'\x1b[?25l' in buf and b'\x1b[?25h\x1b[?1049l' in buf
    os.close(master)
    os.close(slave)
    return proc.returncode, buf

code, data = check('--newyear', '-s', '--in', '500ms', '--length', '1.3s', silent=True)
assert code == 0 and b'GET READY' not in data and b'HAPPY NEW YEAR' in data
stamps = re.findall(rb'LOCAL   (\d{4}-\d\d-\d\d  \d\d:\d\d:\d\d)', data)
assert len(set(stamps)) >= 2, 'clock did not advance'
code, data = check('--christmas', '--in', '200ms', '--length', '200ms')
assert code == 0 and b'GET READY' in data and b'MERRY CHRISTMAS' in data
code, data = check('--demo', interrupt=True)
assert code == 130 and b'HAPPY NEW YEAR' not in data
print('PTY checks passed')
