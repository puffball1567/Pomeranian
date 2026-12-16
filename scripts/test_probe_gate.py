"""A failed native check must report its diagnostic and stop compilation."""

import importlib.util
from pathlib import Path
import subprocess
from types import SimpleNamespace
import unittest
from unittest.mock import patch

spec = importlib.util.spec_from_file_location(
    "probes", Path(__file__).with_name("measure-temporary-members.py"))
probes = importlib.util.module_from_spec(spec)
spec.loader.exec_module(probes)


class ProbeGateTest(unittest.TestCase):
    def test_rejection_precedes_compilation(self):
        cases = [
            ('{"tool":"koichiro","findings":[{"file":"field.cpp","line":12,'
             '"code":"UNVALIDATED_INDEX","message":"unknown extent"}]}',
             "field.cpp:12 UNVALIDATED_INDEX unknown extent"),
            ('{"tool":"koichiro","findings":[]}', "Koichiro failed"),
            ("incomplete report", "Koichiro failed"),
        ]
        args = SimpleNamespace(koichiro=Path("checker"), cxx="clang++")
        for output, diagnostic in cases:
            result = subprocess.CompletedProcess([], 1, output, "")
            with self.subTest(output=output), patch.object(probes.checks, "invoke", return_value=result), \
                    patch.object(probes.subprocess, "run") as compiler:
                with self.assertRaisesRegex(RuntimeError, diagnostic):
                    probes.compile_unit(args, Path("."), Path("probe.cpp"))
                compiler.assert_not_called()
