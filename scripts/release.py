import argparse
from pathlib import Path
import re
import subprocess

STEPS = {'normal': 1, 'major': 10, 'extra': 100}
SOURCE = Path('internal/fusiongate/version.go')
ROOT = Path('VERSION')
LOG = Path('CHANGELOG.md')
DECL = re.compile(r'^const Version = "([^"]+)"$', re.M)


def number(version):
    match = re.fullmatch(r'V(0|[1-9][0-9]*)\.([0-9]{2})', version)
    if not match:
        raise ValueError(f'invalid version {version!r}; expected V3.95 format')
    return int(match[1]) * 100 + int(match[2])


def bump(version, level):
    major, minor = divmod(number(version) + STEPS[level], 100)
    return f'V{major}.{minor:02d}'


def validate(version, root, log):
    number(version)
    if root != version:
        raise ValueError(f'VERSION must match {SOURCE}: {version}')
    releases = re.findall(r'^## (V\S+)', log, re.M)
    if not releases or releases[0] != version or releases.count(version) != 1:
        raise ValueError(f'CHANGELOG.md must start with a unique ## {version} release')


def is_product_path(path):
    return not (path.endswith('.md') or path == 'dev' or path.startswith(('deploy/', 'docs/', 'scripts/', '.github/')))


def check_delta(old, new, paths):
    product = any(is_product_path(path) for path in paths)
    if old == new and not product:
        return
    if number(new) - number(old) not in STEPS.values():
        raise ValueError(f'{old} -> {new}: use bash dev bump, bump-major or bump-extra')


def git(*args):
    return subprocess.check_output(['git', *args], text=True)


def main():
    parser = argparse.ArgumentParser()
    parser.add_argument('action', choices=['check', 'bump'])
    parser.add_argument('--base')
    parser.add_argument('--level', choices=STEPS, default='normal')
    args = parser.parse_args()
    source, log = SOURCE.read_text(), LOG.read_text()
    version, = DECL.findall(source)
    validate(version, ROOT.read_text().removesuffix('\n'), log)
    if args.action == 'bump':
        new = bump(version, args.level)
        updated = log.replace('## ' + version, f'## {new}\n\n- TODO: describe changes\n\n## {version}', 1)
        validate(new, new, updated)
        SOURCE.write_text(DECL.sub(f'const Version = "{new}"', source))
        ROOT.write_text(new + '\n')
        LOG.write_text(updated)
        print(f'{new}: edit CHANGELOG.md before committing')
        return
    if '- TODO: describe changes' in log:
        raise ValueError('replace the placeholder in CHANGELOG.md')
    if args.base:
        base = git('rev-parse', '--verify', '--end-of-options', args.base + '^{commit}').strip()
        old = git('show', base + ':VERSION').strip()
        paths = git('diff', '--no-renames', '--name-only', '-z', base, '--').split('\0')
        paths += git('ls-files', '--others', '--exclude-standard', '-z').split('\0')
        check_delta(old, version, filter(None, paths))
    print('release checks passed:', version)


if __name__ == '__main__':
    try:
        main()
    except ValueError as error:
        raise SystemExit(str(error))
