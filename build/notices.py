"""Collect the license notices of modules linked for the target OS."""
from pathlib import Path
import subprocess as sp

def go(*args):
    return sp.check_output(['go', *args], text=True).strip()

modules = go('list', '-tags', 'ts_omit_logtail', '-deps', '-f',
             '{{with .Module}}{{if not .Main}}{{.Path}} {{.Version}} {{.Dir}}{{end}}{{end}}', '.')
notices = ['Go runtime', Path(go('env', 'GOROOT'), 'LICENSE').read_text()]
for row in sorted(set(modules.splitlines())):
    if not row:
        continue
    name, version, directory = row.split(' ', 2)
    files = sorted(p for p in Path(directory).iterdir() if p.is_file()
                   and p.name.lower().startswith(('license', 'copying', 'notice')))
    if not files:
        raise ValueError(f'No license for {name}')
    notices.append(f'{name} {version}')
    notices.extend(f.read_text(encoding='utf-8',errors='replace') for f in files)
Path('dist').mkdir(exist_ok=True)
Path('dist/Notices.txt').write_text('\n\n'.join(notices), encoding='utf-8')
