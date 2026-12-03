"""Runtime-off bundles must retain actual application dependency licenses."""
import pathlib
import subprocess
import sys
import tempfile
import unittest

class ApplicationNoticesTest(unittest.TestCase):
    def test_runtime_off_copy_retains_application_licenses_without_runtime(self):
        repo = pathlib.Path(__file__).resolve().parents[1]
        with tempfile.TemporaryDirectory() as directory:
            target = pathlib.Path(directory) / 'Resources'
            subprocess.run([sys.executable, str(repo / 'scripts/copy-application-notices.py'), str(target)], check=True)
            self.assertIn('Simplified Chinese', (target / 'THIRD-PARTY-NOTICES.md').read_text())
            for module in ('goldmark', 'gocc', 'cedar'):
                files = list((target / 'application-licenses' / module).glob('*'))
                self.assertTrue(files, module)
                self.assertTrue(any('Permission is hereby granted' in f.read_text() or 'Apache License' in f.read_text() or 'BSD 2-Clause License' in f.read_text() for f in files))
            self.assertFalse((target / 'runtime').exists())
