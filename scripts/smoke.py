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
    with subprocess.Popen([sys.argv[1], *args], stdin=subprocess.DEVNULL, stdout=slave,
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
                if interrupt and b'\x1b[K' in buf:
                    proc.terminate()
                    interrupt = False
            elif proc.poll() is not None:
                break
        assert b'\x1b[?25l' in buf and b'\x1b[?25h\x1b[?1049l' in buf
    os.close(master)
    os.close(slave)
    return proc.returncode, buf

code, data = check('--newyear', '-s', '--show-target', '--in', '500ms', '--length', '1.3s', silent=True)
assert code == 0 and b' until ' not in data and b'TARGET' not in data and b'HAPPY NEW YEAR' in data
stamps = re.findall(rb'LOCAL   (\d{4}-\d\d-\d\d  \d\d:\d\d:\d\d)', data)
assert len(set(stamps)) >= 2, 'clock did not advance'
code, data = check('--christmas', '--in', '200ms', '--length', '200ms', '--show-target')
assert code == 0 and b'00:00:01 until CHRISTMAS' in data and b'TARGET  ' in data and b'MERRY CHRISTMAS' in data
code, data = check('--newyear', '--in', '25h', interrupt=True)
assert code == 130 and b'HAPPY NEW YEAR' not in data
assert b'1 Day and' in data and b'until NEWYEAR' in data and b'####' in data and b'TARGET' not in data
for flags in ([], ['--show-target'], ['--show-target', '-s']):
    output = subprocess.check_output([sys.argv[1], '--christmas', '--in', '100ms', *flags])
    lines = output.splitlines()
    assert lines[-1] == b'MERRY CHRISTMAS'
    if '-s' in flags:
        assert len(lines) == 1
    else:
        assert lines[0] == b'00:00:01 until CHRISTMAS'
        assert (b'TARGET  ' in output) == ('--show-target' in flags)
print('PTY and plain output checks passed')
