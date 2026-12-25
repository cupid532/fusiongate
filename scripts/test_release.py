from pathlib import Path
import shutil
import subprocess
import tempfile
import unittest
import release as r


class ReleaseTests(unittest.TestCase):
    def test_increments(self):
        for old, level, new in [('V3.99', 'normal', 'V4.00'),
                                ('V3.82', 'major', 'V3.92'),
                                ('V3.95', 'major', 'V4.05'),
                                ('V3.95', 'extra', 'V4.95')]:
            self.assertEqual(r.bump(old, level), new)

    def test_invalid_versions(self):
        for version in ('V3.9', 'V03.95', 'v3.95', 'V3.950'):
            with self.assertRaises(ValueError):
                r.number(version)

    def test_product_change(self):
        for new in ('V3.95', 'V3.94', 'V3.97'):
            with self.assertRaises(ValueError):
                r.check_delta('V3.95', new, ['internal/fusiongate/gateway.go'])
        r.check_delta('V3.95', 'V3.95', ['README.md', 'dev', 'scripts/release.py', 'deploy/install.sh'])
        r.check_delta('V3.95', 'V3.96', ['web/src/main.tsx'])

    def test_ci_runs_the_same_repository_check(self):
        for name in ('.github/workflows/ci.yml', '.github/workflows/container.yml'):
            text = Path(name).read_text()
            self.assertIn('bash dev check', text, f'{name} must call the local verification command')
            self.assertNotIn('go test -race', text, f'{name} must not duplicate the dev check test command')

    def test_no_tracked_secrets_or_deployment_data(self):
        result = subprocess.run(['git', 'ls-files'], capture_output=True, text=True)
        if result.returncode != 0:
            self.skipTest('git metadata unavailable')
        for path in result.stdout.splitlines():
            if path == '.env.example':
                continue
            forbidden = (path == '.env' or path.startswith('.env.') or path.startswith('data/')
                         or path.endswith(('.db', '.db-wal', '.db-shm')))
            self.assertFalse(forbidden, f'tracked forbidden path: {path}')

    def test_mismatches(self):
        for root, log in [('V3.94', '## V3.95'), ('V3.95', '## V3.94\n## V3.95'),
                          ('V3.95', '## V3.95\n## V3.95')]:
            with self.assertRaises(ValueError):
                r.validate('V3.95', root, log)


class CommandTests(unittest.TestCase):
    def test_release_cycle(self):
        with tempfile.TemporaryDirectory() as directory:
            root = Path(directory)
            for name in ('dev', 'scripts/release.py'):
                (root / name).parent.mkdir(parents=True, exist_ok=True)
                shutil.copy(name, root / name)

            (root / r.SOURCE).parent.mkdir(parents=True)
            (root / r.SOURCE).write_text('const Version = "V3.99"\n')
            (root / r.ROOT).write_text('V3.99\n')
            (root / r.LOG).write_text('# Changelog\n\n## V3.99\n')

            def run(*args, ok=True):
                result = subprocess.run(args, cwd=root, capture_output=True, text=True)
                self.assertEqual(result.returncode == 0, ok, result.stderr)

            run('git', 'init', '-q')
            run('git', 'add', '.')
            run('git', '-c', 'user.name=Test', '-c', 'user.email=test@example.org',
                'commit', '-qm', 'baseline')
            check = ('bash', 'dev', 'check-version', '--base', 'HEAD')
            run(*check)
            (root / 'new.go').touch()
            run(*check, ok=False)
            old = (root / r.ROOT).read_text().strip()
            run('bash', 'dev', 'bump')
            self.assertEqual((root / r.ROOT).read_text().strip(), r.bump(old, 'normal'))
            run(*check, ok=False)
            log = root / r.LOG
            log.write_text(log.read_text().replace('TODO: describe changes', 'example'))
            run(*check)


if __name__ == '__main__':
    unittest.main()
