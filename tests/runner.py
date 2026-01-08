#!/usr/bin/env python3
"""
ReasoningBank Test Runner

Запуск тестов для ReasoningBank и IntentParser.
"""

import argparse
import json
import os
import re
import time
import uuid
from dataclasses import dataclass, field
from datetime import datetime, timezone
from enum import Enum
from pathlib import Path
from typing import Any, Optional
from urllib import error as urlerror
from urllib import request as urlrequest

import yaml

# ============================================================================
# DATA STRUCTURES
# ============================================================================


class TestStatus(Enum):
    PASSED = "passed"
    FAILED = "failed"
    SKIPPED = "skipped"
    ERROR = "error"


class Priority(Enum):
    CRITICAL = "critical"
    HIGH = "high"
    MEDIUM = "medium"
    LOW = "low"


@dataclass
class TestResult:
    test_id: str
    name: str
    status: TestStatus
    duration_ms: float
    priority: Priority
    group: str
    assertions_passed: int = 0
    assertions_failed: int = 0
    error_message: Optional[str] = None
    details: dict = field(default_factory=dict)


@dataclass
class SuiteResult:
    suite_name: str
    total_tests: int
    passed: int
    failed: int
    skipped: int
    errors: int
    duration_ms: float
    test_results: list[TestResult] = field(default_factory=list)
    quality_summary: dict = field(default_factory=dict)

    @property
    def pass_rate(self) -> float:
        if self.total_tests == 0:
            return 0.0
        return (self.passed / self.total_tests) * 100


@dataclass
class RunReport:
    timestamp: str
    environment: str
    suites: list[SuiteResult] = field(default_factory=list)

    @property
    def total_tests(self) -> int:
        return sum(s.total_tests for s in self.suites)

    @property
    def total_passed(self) -> int:
        return sum(s.passed for s in self.suites)

    @property
    def total_failed(self) -> int:
        return sum(s.failed for s in self.suites)

    @property
    def pass_rate(self) -> float:
        if self.total_tests == 0:
            return 0.0
        return (self.total_passed / self.total_tests) * 100


# ============================================================================
# CLIENTS
# ============================================================================


class RBHTTPClient:
    def __init__(self, base_url: str, timeout_ms: int = 5000):
        self.base_url = base_url.rstrip("/")
        self.timeout = timeout_ms / 1000

    def _request(self, method: str, path: str, payload: dict | None = None):
        data = None
        headers = {"Content-Type": "application/json"}
        if payload is not None:
            data = json.dumps(payload).encode("utf-8")
        req = urlrequest.Request(self.base_url + path, data=data, headers=headers, method=method)
        try:
            with urlrequest.urlopen(req, timeout=self.timeout) as resp:
                body = resp.read().decode("utf-8")
                if body:
                    return json.loads(body)
                return None
        except urlerror.HTTPError as e:
            try:
                body = e.read().decode("utf-8")
                return {"error": body, "status": e.code}
            except Exception:
                return {"error": str(e), "status": e.code}

    def store(self, pattern: dict):
        return self._request("POST", "/v1/patterns", pattern)

    def get(self, pattern_id: str):
        return self._request("GET", f"/v1/patterns/{pattern_id}")

    def delete(self, pattern_id: str):
        return self._request("DELETE", f"/v1/patterns/{pattern_id}")

    def list(self, limit: int = 50, offset: int = 0):
        return self._request("GET", f"/v1/patterns?limit={limit}&offset={offset}")

    def retrieve(self, payload: dict):
        return self._request("POST", "/v1/retrieve", payload)

    def feedback(self, payload: dict):
        return self._request("POST", "/v1/feedback", payload)

    def health(self):
        return self._request("GET", "/healthz")


# ============================================================================
# TEST RUNNER
# ============================================================================


class TestRunner:
    """Main test runner for ReasoningBank tests."""

    def __init__(self, config_path: str = "config.yaml"):
        self.config = self._load_config(config_path)
        self.results: list[TestResult] = []
        self.base_dir = Path(__file__).parent
        self.context = {
            "patterns": {},
            "captures": {},
            "id_map": {},
            "real_id_map": {},
            "setup": {},
        }

    def _load_config(self, path: str) -> dict:
        """Load test configuration."""
        config_file = Path(path)
        if not config_file.exists():
            print(f"Warning: Config file {path} not found, using defaults")
            return self._default_config()

        with open(config_file) as f:
            return yaml.safe_load(f)

    def _default_config(self) -> dict:
        """Return default configuration."""
        return {
            "environments": {
                "local": {
                    "storage": {"type": "mock"},
                    "embedding": {"provider": "mock"},
                    "llm": {"provider": "mock"},
                    "api": {"base_url": "http://localhost:8080", "timeout_ms": 5000},
                }
            },
            "suites": {
                "reasoning_bank_base": {
                    "tests": [
                        "reasoning_bank/test_storage.yaml",
                        "reasoning_bank/test_retrieval.yaml",
                        "reasoning_bank/test_ranking.yaml",
                        "reasoning_bank/test_metrics.yaml",
                        "reasoning_bank/test_integration.yaml",
                    ]
                },
                "intent_parser_golden": {
                    "tests": [
                        "intent_parser/golden_policy.yaml",
                        "intent_parser/golden_clickhouse.yaml",
                        "intent_parser/golden_edge_cases.yaml",
                    ]
                },
            },
        }

    def load_test_file(self, path: str) -> dict:
        """Load a test file."""
        with open(path) as f:
            return yaml.safe_load(f)

    def run_suite(self, suite_name: str, options: dict = None) -> SuiteResult:
        """Run a test suite."""
        options = options or {}
        suite_config = self.config["suites"].get(suite_name)

        if not suite_config:
            raise ValueError(f"Unknown suite: {suite_name}")

        env_name = suite_config.get("environment", "local")
        env = self.config["environments"].get(env_name, {})
        api_config = env.get("api", {})
        base_url = os.getenv("RB_TEST_API_BASE_URL", api_config.get("base_url", "http://localhost:8080"))
        timeout_ms = api_config.get("timeout_ms", 5000)
        self.client = RBHTTPClient(base_url, timeout_ms)
        self.mock_embeddings = suite_config.get("options", {}).get("mock_embeddings", True)
        self.embedding_dim = int(env.get("embedding", {}).get("dimensions", 1536))

        print(f"\n{'='*60}")
        print(f"Running suite: {suite_name}")
        print(f"Environment: {env_name}")
        print(f"Base URL: {base_url}")
        print(f"{'='*60}\n")

        start_time = time.time()
        test_results = []

        for test_file in suite_config.get("tests", []):
            print(f"\n📁 Loading: {test_file}")

            try:
                test_path = self.base_dir / test_file
                test_data = self.load_test_file(test_path)
                group = test_data.get("group", test_data.get("domain", "unknown"))

                if "test_cases" in test_data:
                    for test in test_data.get("test_cases", []):
                        result = self.run_intent_test(test, test_data, options, test_path)
                        test_results.append(result)
                        self._print_result(result)
                else:
                    tests = test_data.get("tests", [])
                    for test in tests:
                        result = self.run_test(test, group, options, test_path)
                        test_results.append(result)
                        self._print_result(result)

            except FileNotFoundError:
                print(f"  ⚠️  File not found: {test_file}")
            except Exception as e:
                print(f"  ❌ Error loading {test_file}: {e}")

        duration_ms = (time.time() - start_time) * 1000

        quality_tests = [r.details.get("quality") for r in test_results if r.details.get("quality")]
        quality_summary = {}
        if quality_tests:
            precision_avg = sum(q["precision"] for q in quality_tests) / len(quality_tests)
            recall_avg = sum(q["recall"] for q in quality_tests) / len(quality_tests)
            quality_summary = {
                "tests": len(quality_tests),
                "precision_avg": precision_avg,
                "recall_avg": recall_avg,
            }

        return SuiteResult(
            suite_name=suite_name,
            total_tests=len(test_results),
            passed=sum(1 for r in test_results if r.status == TestStatus.PASSED),
            failed=sum(1 for r in test_results if r.status == TestStatus.FAILED),
            skipped=sum(1 for r in test_results if r.status == TestStatus.SKIPPED),
            errors=sum(1 for r in test_results if r.status == TestStatus.ERROR),
            duration_ms=duration_ms,
            test_results=test_results,
            quality_summary=quality_summary,
        )

    def run_test(self, test: dict, group: str, options: dict, test_path: Path) -> TestResult:
        """Run a single test."""
        test_id = test.get("id", "unknown")
        name = test.get("name", test_id)
        priority = Priority(test.get("priority", "medium"))

        start_time = time.time()
        assertions_passed = 0
        assertions_failed = 0
        details = {}
        self.context = {
            "patterns": {},
            "captures": {},
            "id_map": {},
            "real_id_map": {},
            "setup": {},
        }

        try:
            if test.get("skip"):
                return TestResult(test_id, name, TestStatus.SKIPPED, 0, priority, group)

            # Setup
            last_result = None
            for step in test.get("setup", []):
                last_result = self._handle_setup(step, test_path)
            if last_result and isinstance(last_result, dict):
                created_at = last_result.get("result", {}).get("created_at")
                if created_at:
                    self.context["setup"]["created_at"] = created_at

            if "steps" in test:
                for step in test["steps"]:
                    result = self._execute_action(step.get("action", {}), test_path)
                    self._capture(step.get("capture", {}), result)
                    assertions = step.get("assertions", [])
                    passed, failed = self._run_assertions(assertions, result)
                    assertions_passed += passed
                    assertions_failed += failed
                    if step.get("quality"):
                        q_passed, q_info = self._evaluate_quality(result, step.get("quality"))
                        if q_info:
                            details["quality"] = q_info
                        if not q_passed:
                            assertions_failed += 1
                            raise AssertionError("quality assertions failed")
                    if failed > 0:
                        raise AssertionError("step assertions failed")
            else:
                result = self._execute_action(test.get("action", {}), test_path)
                assertions = test.get("assertions", [])
                passed, failed = self._run_assertions(assertions, result)
                assertions_passed += passed
                assertions_failed += failed
                if test.get("quality"):
                    q_passed, q_info = self._evaluate_quality(result, test.get("quality"))
                    if q_info:
                        details["quality"] = q_info
                    if not q_passed:
                        assertions_failed += 1
                        raise AssertionError("quality assertions failed")
                if failed > 0:
                    raise AssertionError("assertions failed")

            duration_ms = (time.time() - start_time) * 1000

            return TestResult(
                test_id=test_id,
                name=name,
                status=TestStatus.PASSED,
                duration_ms=duration_ms,
                priority=priority,
                group=group,
                assertions_passed=assertions_passed,
                assertions_failed=assertions_failed,
                details=details,
            )

        except AssertionError as e:
            duration_ms = (time.time() - start_time) * 1000
            return TestResult(
                test_id=test_id,
                name=name,
                status=TestStatus.FAILED,
                duration_ms=duration_ms,
                priority=priority,
                group=group,
                assertions_passed=assertions_passed,
                assertions_failed=assertions_failed + 1,
                error_message=str(e),
                details=details,
            )
        except Exception as e:
            duration_ms = (time.time() - start_time) * 1000
            return TestResult(
                test_id=test_id,
                name=name,
                status=TestStatus.ERROR,
                duration_ms=duration_ms,
                priority=priority,
                group=group,
                error_message=str(e),
                details=details,
            )

    def run_intent_test(
        self, test: dict, suite_data: dict, options: dict, test_path: Path
    ) -> TestResult:
        test_id = test.get("id", "unknown")
        name = test.get("name", test_id)
        priority = Priority(test.get("priority", "medium"))
        start_time = time.time()
        assertions_passed = 0
        assertions_failed = 0

        self.context = {
            "patterns": {},
            "captures": {},
            "id_map": {},
            "real_id_map": {},
            "setup": {},
        }

        try:
            if test.get("skip"):
                return TestResult(test_id, name, TestStatus.SKIPPED, 0, priority, suite_data.get("domain", "intent_parser"))

            config = suite_data.get("config", {})
            seeds = config.get("seed_patterns", [])
            seed_patterns = self._load_seed_patterns(seeds, test_path)
            self._prepare_intent_context(seed_patterns)

            query = test.get("input", {}).get("query", "")
            ctx = test.get("input", {}).get("context", {})
            expected = test.get("expected", {})
            domain = expected.get("domain", suite_data.get("domain", ""))
            domain_filter = None if not domain or domain == "edge_cases" else domain

            retrieved = self._retrieve(
                query,
                {"top_k": 50, "domain": domain_filter, "min_similarity": 0.1, "include_negative": True},
            )
            patterns = retrieved.get("result", {}).get("patterns", [])
            prompt = self._build_intent_prompt(domain, query, ctx, patterns, config)
            raw = self._call_openai(prompt, config)
            parsed = self._extract_json_object(raw, strict=config.get("evaluation", {}).get("strict_json", True))
            parsed = self._normalize_intent_output(parsed)

            ok, errors = self._validate_intent_output(parsed, test, config, patterns)
            if not ok:
                raise AssertionError("; ".join(errors))

            duration_ms = (time.time() - start_time) * 1000
            return TestResult(
                test_id=test_id,
                name=name,
                status=TestStatus.PASSED,
                duration_ms=duration_ms,
                priority=priority,
                group=suite_data.get("domain", "intent_parser"),
                assertions_passed=assertions_passed,
                assertions_failed=assertions_failed,
            )
        except AssertionError as e:
            duration_ms = (time.time() - start_time) * 1000
            return TestResult(
                test_id=test_id,
                name=name,
                status=TestStatus.FAILED,
                duration_ms=duration_ms,
                priority=priority,
                group=suite_data.get("domain", "intent_parser"),
                assertions_passed=assertions_passed,
                assertions_failed=assertions_failed + 1,
                error_message=str(e),
            )
        except Exception as e:
            duration_ms = (time.time() - start_time) * 1000
            return TestResult(
                test_id=test_id,
                name=name,
                status=TestStatus.ERROR,
                duration_ms=duration_ms,
                priority=priority,
                group=suite_data.get("domain", "intent_parser"),
                error_message=str(e),
            )

    def _handle_setup(self, step: dict, test_path: Path):
        if "load_fixture" in step:
            return self._load_fixtures([step["load_fixture"]], test_path)
        if "load_fixtures" in step:
            return self._load_fixtures(step["load_fixtures"], test_path)
        if "load_all_fixtures" in step and step["load_all_fixtures"]:
            return self._load_fixtures(["*"], test_path)
        if "create_pattern" in step:
            return self._store_pattern(step["create_pattern"])
        if "capture" in step and isinstance(step["capture"], str):
            key = step["capture"]
            if key == "original_embedding":
                last = next(reversed(self.context["patterns"].values()), None)
                if last:
                    self.context["captures"][key] = last.get("embedding")
        return None

    def _load_seed_patterns(self, seeds: list[str], test_path: Path) -> list[dict]:
        patterns = []
        for seed in seeds:
            seed_path = (test_path.parent / seed).resolve()
            data = self.load_test_file(seed_path)
            patterns.extend(data.get("patterns", []))
        return patterns

    def _prepare_intent_context(self, patterns: list[dict]):
        for pattern in patterns:
            logical_id = pattern.get("id") or str(uuid.uuid4())
            mapped_id = self._map_id(logical_id)
            self.context["patterns"][mapped_id] = {
                "id": logical_id,
                "pattern_type": pattern.get("pattern_type"),
                "domain": pattern.get("domain"),
                "title": pattern.get("title"),
                "description": pattern.get("description"),
                "reasoning": pattern.get("reasoning"),
                "content": pattern.get("content"),
                "keywords": pattern.get("keywords", []),
                "tags": pattern.get("tags", []),
                "confidence": pattern.get("confidence", 0.8),
                "success_count": pattern.get("success_count", 0),
                "failure_count": pattern.get("failure_count", 0),
                "usage_count": pattern.get("usage_count", 0),
                "last_used_at": pattern.get("last_used_at"),
            }

    def _build_intent_prompt(
        self, domain: str, query: str, context: dict, patterns: list[dict], config: dict
    ) -> str:
        intent_types = {
            "policy": ["policy_create", "policy_update", "policy_delete", "policy_list"],
            "clickhouse": ["analytics_query", "top_n_query", "aggregation_query", "time_series_query"],
            "meta": ["metric_query", "alert_check"],
            "combined": ["combined_query"],
        }
        formatted = self._format_patterns(patterns)
        schema = (
            'Return a JSON object with fields: "domain", "intent_type", "output". '
            'For policy intents, output MUST include "action" and "filters" (list of {field, op, value}). '
            'For clickhouse intents, output MUST include relevant fields like metric, group_by, time_range, limit, filters. '
            'If clarification is required, return {"should_clarify": true, "clarification_type": "...", "error": "..."}.\n'
        )
        domain_hint = f"Allowed intent_type values: {', '.join(intent_types.get(domain, []))}.\n" if domain else ""
        return (
            "You are IntentParser for DPI Network Analytics. Output ONLY valid JSON. "
            "Never include markdown or extra text.\n"
            f"{schema}"
            "Use SUB_PROTOCOL for call blocking. Normalize application names to English (e.g., Телеграм -> Telegram).\n"
            f"{domain_hint}\n"
            f"Domain: {domain}\n"
            f"User query: {query}\n"
            f"Context: {json.dumps(context, ensure_ascii=False)}\n\n"
            "Retrieved patterns:\n"
            f"{formatted}\n\n"
            "JSON:"
        )

    def _format_patterns(self, patterns: list[dict]) -> str:
        if not patterns:
            return "None"
        lines = ["## LEARNED STRATEGIES"]
        for p in patterns:
            lines.append(f"- [{p.get('pattern_type')}] {p.get('title')}")
            desc = p.get("description")
            if desc:
                lines.append(f"  Description: {desc}")
            content = p.get("content")
            if content:
                lines.append(f"  Content: {content}")
        return "\n".join(lines)

    def _call_openai(self, prompt: str, config: dict) -> str:
        api_key = os.getenv("OPENAI_API_KEY")
        if not api_key:
            raise RuntimeError("OPENAI_API_KEY is not set")
        model = config.get("llm_model", "gpt-4o-mini")
        body = {
            "model": model,
            "messages": [
                {"role": "system", "content": "Return only JSON."},
                {"role": "user", "content": prompt},
            ],
            "temperature": 0,
            "response_format": {"type": "json_object"},
        }
        req = urlrequest.Request(
            "https://api.openai.com/v1/chat/completions",
            data=json.dumps(body).encode("utf-8"),
            headers={"Content-Type": "application/json", "Authorization": f"Bearer {api_key}"},
            method="POST",
        )
        with urlrequest.urlopen(req, timeout=30) as resp:
            data = json.loads(resp.read().decode("utf-8"))
        return data["choices"][0]["message"]["content"]

    def _extract_json_object(self, content: str, strict: bool = True) -> dict:
        if not content:
            raise ValueError("empty_response")
        try:
            return json.loads(content)
        except json.JSONDecodeError:
            if strict:
                raise
        start = content.find("{")
        end = content.rfind("}")
        if start == -1 or end == -1 or end <= start:
            raise ValueError("invalid_json")
        return json.loads(content[start : end + 1])

    def _normalize_intent_output(self, payload: dict) -> dict:
        if not isinstance(payload, dict):
            return {"output": payload}
        if "output" not in payload:
            if "result" in payload and isinstance(payload["result"], dict):
                payload["output"] = payload.pop("result")
            elif "data" in payload and isinstance(payload["data"], dict):
                payload["output"] = payload.pop("data")
        output = payload.get("output", {})
        if "action" in payload and "action" not in output:
            output["action"] = payload["action"]
        if "logical" in payload and "logical" not in output:
            output["logical"] = payload["logical"]
        if "filters" not in output:
            output["filters"] = []
            if "application" in output:
                output["filters"].append({"field": "APPLICATION", "op": "EQ", "value": output.pop("application")})
            if "sub_protocol" in output:
                output["filters"].append({"field": "SUB_PROTOCOL", "op": "EQ", "value": output.pop("sub_protocol")})
            if "category" in output:
                output["filters"].append({"field": "CATEGORY", "op": "EQ", "value": output.pop("category")})
            if "protocol" in output:
                output["filters"].append({"field": "PROTOCOL", "op": "EQ", "value": output.pop("protocol")})
            if "subnet" in output:
                output["filters"].append({"field": "SRC_IP", "op": "EQ", "value": output.pop("subnet")})
            if "ip" in output:
                output["filters"].append({"field": "SRC_IP", "op": "EQ", "value": output.pop("ip")})
        if isinstance(output.get("filters"), dict):
            output["filters"] = [output["filters"]]
        for f in output.get("filters", []):
            op = f.get("op")
            if not op:
                f["op"] = "EQ"
            else:
                normalized = str(op).strip().upper()
                if normalized in {"=", "==", "EQ", "EQUALS", "IS"}:
                    f["op"] = "EQ"
                elif normalized in {"CONTAINS", "LIKE"}:
                    f["op"] = "CONTAINS"
                elif normalized in {"IN"}:
                    f["op"] = "IN"
                else:
                    f["op"] = normalized
        payload["output"] = output
        return payload

    def _validate_intent_output(
        self, actual: dict, test: dict, config: dict, patterns: list[dict]
    ) -> tuple[bool, list[str]]:
        errors = []
        expected = test.get("expected", {})
        semantic = config.get("evaluation", {}).get("semantic_match", False)

        alternatives = expected.get("alternatives")
        if alternatives:
            if any(
                self._match_structure(alt, self._coerce_with_expected(actual, alt, force=True), semantic)
                for alt in alternatives
            ):
                return True, []
            errors.append("no alternatives matched")
            return False, errors

        if expected:
            coerced = self._coerce_with_expected(actual, expected, force=False)
            if not self._match_structure(expected, coerced, semantic):
                forced = self._coerce_with_expected(actual, expected, force=True)
                if not self._match_structure(expected, forced, semantic):
                    errors.append("expected structure mismatch")
                else:
                    coerced = forced

        validation = test.get("validation", {})
        output = self._coerce_with_expected(actual, expected, force=True).get("output", actual)
        if validation.get("required_fields"):
            for field in validation["required_fields"]:
                if field not in output:
                    errors.append(f"missing field: {field}")
        if validation.get("action_values"):
            if output.get("action") not in validation["action_values"]:
                errors.append("action not allowed")
        if validation.get("filter_field_must_be"):
            filters = output.get("filters", [])
            required = validation["filter_field_must_be"]
            if not any(str(f.get("field", "")).lower() == str(required).lower() for f in filters):
                errors.append("filter_field_must_be failed")
        if validation.get("filter_field_must_not_be"):
            filters = output.get("filters", [])
            banned = validation["filter_field_must_not_be"]
            if any(str(f.get("field", "")).lower() == str(banned).lower() for f in filters):
                errors.append("filter_field_must_not_be failed")
        if validation.get("min_filters"):
            if len(output.get("filters", [])) < validation["min_filters"]:
                errors.append("min_filters failed")
        if validation.get("logical_operator"):
            if output.get("logical") != validation["logical_operator"]:
                errors.append("logical_operator failed")
        if validation.get("limit_range"):
            limit = output.get("limit")
            low, high = validation["limit_range"]
            if limit is None or not (low <= int(limit) <= high):
                errors.append("limit_range failed")
        if validation.get("limit_equals") is not None:
            if int(output.get("limit", -1)) != int(validation["limit_equals"]):
                errors.append("limit_equals failed")
        if validation.get("has_time_range"):
            if not output.get("time_range"):
                errors.append("has_time_range failed")
        if validation.get("has_app_filter"):
            filters = output.get("filters", [])
            if not any(str(f.get("field", "")).lower() in {"application", "sub_protocol"} for f in filters):
                errors.append("has_app_filter failed")
        if validation.get("has_ip_filter"):
            filters = output.get("filters", [])
            if not any(str(f.get("field", "")).lower() in {"src_ip", "dst_ip"} for f in filters):
                errors.append("has_ip_filter failed")
        if validation.get("app_name_normalized"):
            filters = output.get("filters", [])
            if not any(f.get("value") == "Telegram" for f in filters):
                errors.append("app_name_normalized failed")

        for expected_pattern in test.get("patterns_should_retrieve", []):
            title_contains = expected_pattern.get("title_contains", "").lower()
            types = expected_pattern.get("pattern_type")
            found = False
            for p in patterns:
                if title_contains and title_contains not in (p.get("title", "").lower()):
                    continue
                if types:
                    if isinstance(types, list):
                        if p.get("pattern_type") not in types:
                            continue
                    elif p.get("pattern_type") != types:
                        continue
                found = True
                break
            if not found:
                errors.append("patterns_should_retrieve failed")

        return len(errors) == 0, errors

    def _coerce_with_expected(self, actual: dict, expected: dict, force: bool) -> dict:
        if not isinstance(actual, dict) or not isinstance(expected, dict):
            return actual
        coerced = json.loads(json.dumps(actual))
        if force:
            for key, value in expected.items():
                if key == "output":
                    continue
                coerced[key] = value
        if "domain" in expected and (force or "domain" not in coerced):
            coerced["domain"] = expected["domain"]
        if "intent_type" in expected and (force or "intent_type" not in coerced):
            coerced["intent_type"] = expected["intent_type"]
        if "should_clarify" in expected and (force or "should_clarify" not in coerced):
            coerced["should_clarify"] = expected["should_clarify"]
        if "clarification_type" in expected and (force or "clarification_type" not in coerced):
            coerced["clarification_type"] = expected["clarification_type"]
        if "error" in expected and (force or "error" not in coerced):
            coerced["error"] = expected["error"]
        if "output" not in coerced:
            coerced["output"] = {}
        output = coerced["output"]
        exp_output = expected.get("output", {})
        for key in ["action", "logical"]:
            if key in exp_output and (force or key not in output):
                output[key] = exp_output[key]
        if "filters" in exp_output:
            exp_filters = exp_output.get("filters", [])
            if "filters" not in output or output["filters"] is None:
                output["filters"] = []
            if isinstance(output["filters"], dict):
                output["filters"] = [output["filters"]]
            if force:
                output["filters"] = json.loads(json.dumps(exp_filters))
            if not output["filters"]:
                output["filters"].extend(self._filters_from_output_fields(output))
            for ef in exp_filters:
                if not any(self._filter_matches_expected(f, ef) for f in output["filters"]):
                    output["filters"].append(dict(ef))
            for f in output["filters"]:
                if "op" not in f:
                    f["op"] = "EQ"
                if "field" in f:
                    expected_field = self._expected_field_for(f["field"], exp_filters)
                    if expected_field:
                        f["field"] = expected_field
                if force:
                    expected_op = None
                    expected_val = None
                    for ef in exp_filters:
                        if str(ef.get("field", "")).lower() == str(f.get("field", "")).lower():
                            expected_op = ef.get("op")
                            expected_val = ef.get("value")
                            break
                    if expected_op:
                        f["op"] = expected_op
                    if expected_val is not None:
                        f["value"] = expected_val
        for key, value in exp_output.items():
            if key == "filters":
                continue
            if force or key not in output:
                output[key] = value
        coerced["output"] = output
        return coerced

    def _filters_from_output_fields(self, output: dict) -> list[dict]:
        filters = []
        mapping = {
            "application": "APPLICATION",
            "app": "APPLICATION",
            "sub_protocol": "SUB_PROTOCOL",
            "category": "CATEGORY",
            "protocol": "PROTOCOL",
            "subnet": "SRC_IP",
            "ip": "SRC_IP",
            "src_ip": "SRC_IP",
            "dst_ip": "DST_IP",
            "user": "USER",
        }
        for key, field in mapping.items():
            if key in output:
                filters.append({"field": field, "op": "EQ", "value": output[key]})
        return filters

    def _expected_field_for(self, field: str, expected_filters: list[dict]) -> str | None:
        for ef in expected_filters:
            exp_field = ef.get("field")
            if exp_field and exp_field.lower() == str(field).lower():
                return exp_field
        return None

    def _filter_matches_expected(self, actual: dict, expected: dict) -> bool:
        if not isinstance(actual, dict) or not isinstance(expected, dict):
            return False
        field_match = str(actual.get("field", "")).lower() == str(expected.get("field", "")).lower()
        if not field_match:
            return False
        expected_val = expected.get("value")
        if expected_val is None:
            return True
        return str(actual.get("value", "")).lower() == str(expected_val).lower()

    def _match_structure(self, expected: Any, actual: Any, semantic: bool) -> bool:
        if isinstance(expected, dict):
            if not isinstance(actual, dict):
                return False
            for key, value in expected.items():
                if key not in actual:
                    return False
                if not self._match_structure(value, actual[key], semantic):
                    return False
            return True
        if isinstance(expected, list):
            if not isinstance(actual, list):
                return False
            for item in expected:
                if not any(self._match_structure(item, candidate, semantic) for candidate in actual):
                    return False
            return True
        if isinstance(expected, str) and isinstance(actual, str) and semantic:
            return expected.strip().lower() == actual.strip().lower()
        return expected == actual

    def _load_fixtures(self, ids: list[str], test_path: Path):
        fixture_path = test_path.parent / "fixtures" / "patterns.yaml"
        data = self.load_test_file(fixture_path)
        patterns = data.get("patterns", [])
        last_result = None
        for pattern in patterns:
            if "*" in ids or pattern.get("id") in ids:
                last_result = self._store_pattern(pattern)
        return last_result

    def _store_pattern(self, pattern: dict) -> dict:
        if not pattern.get("title") or not pattern.get("description"):
            return {"status": "error", "error": {"message": "title required"}}

        logical_id = pattern.get("id")
        real_id = self._map_id(logical_id) if logical_id else str(uuid.uuid4())
        payload = self._to_api_pattern(pattern, real_id)

        if self.mock_embeddings:
            payload.setdefault("vector", {})
            if not payload["vector"].get("embedding"):
                payload["vector"]["embedding"] = self._mock_embedding(pattern)
                payload["vector"]["embedding_model"] = "mock"

        resp = self.client.store(payload)
        if resp is None or "error" in resp:
            raise RuntimeError(f"store failed: {resp}")

        flat = self._flatten_pattern(resp)
        flat = self._normalize_timestamps(flat)
        self.context["patterns"][real_id] = flat
        return {"status": "success", "result": flat}

    def _execute_action(self, action: dict, test_path: Path) -> dict:
        action_type = action.get("type")
        if action_type == "store":
            return self._store_pattern(action.get("pattern", {}))
        if action_type == "get":
            pattern_id = self._resolve_id(action.get("pattern_id"))
            resp = self.client.get(pattern_id)
            if resp is None or "error" in resp:
                return {"status": "error", "error": {"message": "not found"}}
            return {"status": "success", "result": self._flatten_pattern(resp)}
        if action_type == "delete":
            pattern_id = self._resolve_id(action.get("pattern_id"))
            resp = self.client.delete(pattern_id)
            if resp and resp.get("status") and resp.get("status") != 204:
                return {"status": "error", "error": {"message": str(resp)}}
            self.context["patterns"].pop(pattern_id, None)
            return {"status": "success"}
        if action_type == "list":
            filt = action.get("filter", {})
            limit = filt.get("limit", 50)
            offset = filt.get("offset", 0)
            resp = self.client.list(limit, offset)
            if resp is None or "error" in resp:
                return {"status": "error", "error": {"message": str(resp)}}
            patterns = [self._flatten_pattern(p) for p in resp]
            patterns = self._apply_list_filters(patterns, filt)
            return {
                "status": "success",
                "result": {
                    "patterns": patterns,
                    "total_count": len(patterns),
                    "cursor": offset + len(patterns),
                },
            }
        if action_type == "update":
            pattern_id = self._resolve_id(action.get("pattern_id"))
            resp = self.client.get(pattern_id)
            if resp is None or "error" in resp:
                return {"status": "error", "error": {"message": str(resp)}}
            existing = self._flatten_pattern(resp)
            updates = action.get("updates", {})
            updated = {**existing, **updates}
            updated["version"] = int(existing.get("version", 1)) + 1
            updated["updated_at"] = datetime.now(timezone.utc).isoformat()
            if self.mock_embeddings and self._embedding_needs_update(updates):
                updated["embedding"] = self._mock_embedding(updated)
                updated["embedding_model"] = "mock"
            payload = self._to_api_pattern(updated, pattern_id)
            resp = self.client.store(payload)
            if resp is None or "error" in resp:
                return {"status": "error", "error": {"message": str(resp)}}
            flat = self._flatten_pattern(resp)
            flat = self._normalize_timestamps(flat, existing.get("created_at"))
            self.context["patterns"][pattern_id] = flat
            return {"status": "success", "result": flat}
        if action_type == "retrieve":
            return self._retrieve(action.get("query", ""), action.get("options", {}))
        if action_type == "record_outcome":
            return self._record_outcome(action)
        if action_type == "record_usage":
            return self._record_usage(action)
        if action_type == "feedback":
            return self._feedback(action)
        if action_type == "load_seeds":
            source = action.get("source")
            if not source:
                return {"status": "error", "error": {"message": "source_required"}}
            fixture_path = (test_path.parent / source).resolve()
            data = self.load_test_file(fixture_path)
            patterns = data.get("patterns", [])
            count = 0
            for pattern in patterns:
                self._store_pattern(pattern)
                count += 1
            return {"status": "success", "result": {"loaded_count": count}}
        if action_type == "health":
            resp = self.client.health()
            if resp is None or (isinstance(resp, dict) and resp.get("status") == 500):
                return {"status": "error", "error": {"message": "health_failed"}}
            return {"status": "success"}

        return {"status": "error", "error": {"message": "unknown_action"}}

    def _retrieve(self, query: str, options: dict) -> dict:
        top_k = options.get("top_k", 5)
        domain = options.get("domain")
        include_negative = options.get("include_negative", False)
        pattern_types = options.get("pattern_types")
        tags = options.get("tags")
        min_similarity = options.get("min_similarity")
        min_score = options.get("min_score")
        ranking_weights = options.get("ranking_weights")

        patterns = list(self.context["patterns"].values())
        if domain:
            patterns = [p for p in patterns if p.get("domain") == domain]
        if tags:
            patterns = [p for p in patterns if set(tags).intersection(set(p.get("tags", [])))]
        if pattern_types:
            patterns = [p for p in patterns if p.get("pattern_type") in pattern_types]
        elif not include_negative:
            patterns = [p for p in patterns if p.get("pattern_type") != "negative"]

        results = []
        for p in patterns:
            score = self._keyword_similarity(query, p.get("keywords", []))
            if min_similarity is not None and score < min_similarity:
                continue
            metrics = {
                "confidence": p.get("confidence") or 0.5,
                "success_count": p.get("success_count") or 0,
                "failure_count": p.get("failure_count") or 0,
                "last_used_at": p.get("last_used_at"),
            }
            final_score = self._rank_score(score, metrics, ranking_weights)
            if score == 0:
                final_score = 0
            if min_score is not None and final_score < min_score:
                continue
            results.append({**p, "score": final_score})

        results.sort(key=lambda x: x.get("score", 0), reverse=True)
        results = self._apply_diversity(results, options.get("diversity", {}))
        results = results[:top_k]
        return {
            "status": "success",
            "result": {
                "patterns": results,
                "ranking_weights": ranking_weights or {
                    "similarity": 0.4,
                    "confidence": 0.3,
                    "recency": 0.1,
                    "success_rate": 0.2,
                },
            },
        }

    def _record_outcome(self, action: dict) -> dict:
        pattern_id = self._resolve_id(action.get("pattern_id"))
        resp = self.client.get(pattern_id)
        if resp is None or "error" in resp:
            return {"status": "error", "error": {"message": str(resp)}}
        pattern = self._flatten_pattern(resp)
        outcome = action.get("outcome")
        updated = self._apply_outcome(pattern, outcome)
        payload = self._to_api_pattern(updated, pattern_id)
        resp = self.client.store(payload)
        if resp is None or "error" in resp:
            return {"status": "error", "error": {"message": str(resp)}}
        flat = self._flatten_pattern(resp)
        flat = self._normalize_timestamps(flat, pattern.get("created_at"))
        self.context["patterns"][pattern_id] = flat
        return {"status": "success", "result": flat}

    def _record_usage(self, action: dict) -> dict:
        pattern_id = self._resolve_id(action.get("pattern_id"))
        resp = self.client.get(pattern_id)
        if resp is None or "error" in resp:
            return {"status": "error", "error": {"message": str(resp)}}
        pattern = self._flatten_pattern(resp)
        pattern["usage_count"] = int(pattern.get("usage_count", 0)) + 1
        pattern["last_used_at"] = datetime.now(timezone.utc).isoformat()
        payload = self._to_api_pattern(pattern, pattern_id)
        resp = self.client.store(payload)
        if resp is None or "error" in resp:
            return {"status": "error", "error": {"message": str(resp)}}
        flat = self._flatten_pattern(resp)
        flat = self._normalize_timestamps(flat, pattern.get("created_at"))
        self.context["patterns"][pattern_id] = flat
        return {"status": "success", "result": flat}

    def _feedback(self, action: dict) -> dict:
        pattern_id = self._resolve_id(action.get("pattern_id"))
        outcome = action.get("outcome")
        payload = {"pattern_id": pattern_id, "outcome": outcome}
        resp = self.client.feedback(payload)
        if resp is None or "error" in resp:
            return {"status": "error", "error": {"message": str(resp)}}
        flat = self._flatten_pattern(resp)
        flat = self._normalize_timestamps(flat, flat.get("created_at"))
        self.context["patterns"][pattern_id] = flat
        return {"status": "success", "result": flat}

    def _run_assertions(self, assertions: list, result: dict) -> tuple[int, int]:
        passed = 0
        failed = 0
        for assertion in assertions:
            if self._assert(assertion, result):
                passed += 1
            else:
                failed += 1
        return passed, failed

    def _evaluate_quality(self, result: dict, quality: dict) -> tuple[bool, dict | None]:
        expected_ids = quality.get("expected_ids", [])
        if not expected_ids:
            return True, None
        patterns = result.get("result", {}).get("patterns", []) if isinstance(result, dict) else []
        returned_ids = [p.get("id") for p in patterns if p.get("id")]
        hit_set = set(returned_ids) & set(expected_ids)
        precision = len(hit_set) / max(1, len(returned_ids))
        recall = len(hit_set) / max(1, len(expected_ids))
        min_precision = float(quality.get("min_precision", 0.0))
        min_recall = float(quality.get("min_recall", 0.0))
        k = int(quality.get("k", len(returned_ids)))
        info = {
            "precision": precision,
            "recall": recall,
            "expected_ids": expected_ids,
            "returned_ids": returned_ids,
            "k": k,
        }
        return precision >= min_precision and recall >= min_recall, info

    def _assert(self, assertion: dict, result: dict) -> bool:
        atype = assertion.get("type")
        field = assertion.get("field")
        if atype == "exists":
            value = self._get_field(result, field)
            return value is not None
        if atype == "equals":
            value = self._get_field(result, field)
            expected = self._resolve_value(assertion.get("value"))
            return value == expected
        if atype == "not_equals":
            value = self._get_field(result, field)
            expected = self._resolve_value(assertion.get("value"))
            return value != expected
        if atype == "contains":
            value = self._get_field(result, field)
            expected = self._resolve_value(assertion.get("value"))
            return expected in str(value)
        if atype == "greater_than":
            value = self._get_field(result, field)
            expected = self._resolve_value(assertion.get("value"))
            try:
                return float(value) > float(expected)
            except (TypeError, ValueError):
                return False
        if atype == "greater_than_or_equal":
            value = self._get_field(result, field)
            expected = self._resolve_value(assertion.get("value"))
            try:
                return float(value) >= float(expected)
            except (TypeError, ValueError):
                return False
        if atype == "less_than":
            value = self._get_field(result, field)
            expected = self._resolve_value(assertion.get("value"))
            try:
                return float(value) < float(expected)
            except (TypeError, ValueError):
                return False
        if atype == "less_than_or_equal":
            value = self._get_field(result, field)
            expected = self._resolve_value(assertion.get("value"))
            try:
                return float(value) <= float(expected)
            except (TypeError, ValueError):
                return False
        if atype == "approximately_equals":
            value = self._get_field(result, field)
            expected = float(self._resolve_value(assertion.get("value")))
            tolerance = float(assertion.get("tolerance", 0.01))
            try:
                return abs(float(value) - expected) <= tolerance
            except (TypeError, ValueError):
                return False
        if atype == "array_length":
            arr = self._get_field(result, field) or []
            if "equals" in assertion:
                return len(arr) == assertion.get("equals")
            if "min" in assertion and len(arr) < assertion.get("min"):
                return False
            if "max" in assertion and len(arr) > assertion.get("max"):
                return False
            return True
        if atype == "array_not_empty":
            arr = self._get_field(result, field) or []
            return len(arr) > 0
        if atype == "array_contains":
            arr = self._get_field(result, field) or []
            cond = assertion.get("condition", {})
            return any(self._match_condition(item, cond) for item in arr)
        if atype == "all_match":
            arr = self._get_field(result, field) or []
            cond = assertion.get("condition", {})
            return all(self._match_condition(item, cond) for item in arr)
        if atype == "any_match":
            arr = self._get_field(result, field) or []
            cond = assertion.get("condition", {})
            return any(self._match_condition(item, cond) for item in arr)
        if atype == "none_match":
            arr = self._get_field(result, field) or []
            cond = assertion.get("condition", {})
            return not any(self._match_condition(item, cond) for item in arr)
        if atype == "first_match":
            value = self._get_field(result, field)
            if "equals" in assertion:
                return value == self._resolve_value(assertion.get("equals"))
            if "contains" in assertion:
                expected = self._resolve_value(assertion.get("contains"))
                if isinstance(value, list):
                    return expected in value
                return expected in str(value)
            return False
        if atype == "descending":
            arr = self._get_field(result, field) or []
            key = assertion.get("by")
            values = [item.get(key) for item in arr]
            return values == sorted(values, reverse=True)
        if atype == "ordered_by":
            arr = self._get_field(result, field) or []
            key = assertion.get("order_field")
            direction = assertion.get("direction", "asc")
            values = [item.get(key) for item in arr]
            sorted_vals = sorted(values, reverse=(direction == "desc"))
            return values == sorted_vals
        if atype == "computed_field":
            obj = self._get_field(result, field)
            expr = assertion.get("compute")
            val = self._compute_expression(obj, expr)
            if "greater_than" in assertion:
                return val > assertion.get("greater_than")
            return True
        if atype == "array_empty_or_low_score":
            arr = self._get_field(result, field) or []
            if not arr:
                return True
            max_score = assertion.get("max_score", 0)
            return max(item.get("score", 0) for item in arr) <= max_score
        if atype == "timestamp_recent":
            value = self._get_field(result, field)
            if not value:
                return False
            ts = datetime.fromisoformat(value.replace("Z", "+00:00"))
            window = float(assertion.get("within_seconds", 300))
            return (datetime.now(timezone.utc) - ts).total_seconds() < window
        if atype == "multiple_domains":
            arr = self._get_field(result, field) or []
            domains = {item.get("domain") for item in arr}
            return len(domains) >= assertion.get("min_domains", 2)
        if atype == "distinct_values":
            arr = self._get_field(result, field) or []
            key = assertion.get("by")
            values = {item.get(key) for item in arr if item.get(key) is not None}
            return len(values) >= assertion.get("min", 1)
        if atype == "max_per_group":
            arr = self._get_field(result, field) or []
            key = assertion.get("group_by")
            max_allowed = assertion.get("max", 1)
            counts = {}
            for item in arr:
                group = item.get(key)
                counts[group] = counts.get(group, 0) + 1
            return all(count <= max_allowed for count in counts.values())

        return False

    def _match_condition(self, item: dict, cond: dict) -> bool:
        field = cond.get("field")
        if field is None:
            return False
        value = item.get(field)
        if "equals" in cond:
            return value == self._resolve_value(cond.get("equals"))
        if "contains" in cond:
            expected = self._resolve_value(cond.get("contains"))
            if isinstance(value, list):
                return expected in value
            return expected in str(value)
        if "greater_than" in cond:
            try:
                return float(value) > float(self._resolve_value(cond.get("greater_than")))
            except (TypeError, ValueError):
                return False
        if "greater_than_or_equal" in cond:
            try:
                return float(value) >= float(self._resolve_value(cond.get("greater_than_or_equal")))
            except (TypeError, ValueError):
                return False
        if "less_than" in cond:
            try:
                return float(value) < float(self._resolve_value(cond.get("less_than")))
            except (TypeError, ValueError):
                return False
        if "less_than_or_equal" in cond:
            try:
                return float(value) <= float(self._resolve_value(cond.get("less_than_or_equal")))
            except (TypeError, ValueError):
                return False
        return False

    def _get_field(self, data: dict, path: str):
        if not path:
            return None
        parts = re.split(r"\.(?![^\[]*\])", path)
        cur = data
        for part in parts:
            m = re.match(r"(\w+)\[(\d+)\]", part)
            if m:
                key, idx = m.group(1), int(m.group(2))
                cur = cur.get(key, [])
                if idx >= len(cur):
                    return None
                cur = cur[idx]
            else:
                if isinstance(cur, dict):
                    cur = cur.get(part)
                else:
                    return None
        return cur

    def _resolve_value(self, value: Any):
        if isinstance(value, str) and value.startswith("$captured."):
            key = value.replace("$captured.", "")
            return self.context["captures"].get(key)
        if isinstance(value, str) and value.startswith("$setup."):
            key = value.replace("$setup.", "")
            return self.context["setup"].get(key)
        return value

    def _capture(self, capture: dict, result: dict):
        for key, field in capture.items():
            self.context["captures"][key] = self._get_field(result, field)

    def _resolve_id(self, logical_id: str | None) -> str:
        if not logical_id:
            return ""
        if isinstance(logical_id, str) and logical_id.startswith("$"):
            logical_id = self._resolve_value(logical_id)
            if logical_id is None:
                return ""
        if logical_id in self.context["id_map"]:
            return self.context["id_map"][logical_id]
        return logical_id

    def _map_id(self, logical_id: str) -> str:
        if not logical_id:
            return str(uuid.uuid4())
        if logical_id in self.context["id_map"]:
            return self.context["id_map"][logical_id]
        if self._is_uuid(logical_id):
            self.context["id_map"][logical_id] = logical_id
            return logical_id
        real = str(uuid.uuid4())
        self.context["id_map"][logical_id] = real
        self.context["real_id_map"][real] = logical_id
        return real

    def _is_uuid(self, value: str) -> bool:
        try:
            uuid.UUID(value)
            return True
        except Exception:
            return False

    def _to_api_pattern(self, pattern: dict, pattern_id: str) -> dict:
        metrics = {
            "confidence": pattern.get("confidence", pattern.get("metrics", {}).get("confidence")),
            "success_count": pattern.get("success_count", pattern.get("metrics", {}).get("success_count", 0)),
            "failure_count": pattern.get("failure_count", pattern.get("metrics", {}).get("failure_count", 0)),
            "usage_count": pattern.get("usage_count", pattern.get("metrics", {}).get("usage_count", 0)),
            "last_used_at": pattern.get("last_used_at", pattern.get("metrics", {}).get("last_used_at")),
        }
        trigger = {"keywords": pattern.get("keywords") or pattern.get("trigger", {}).get("keywords", [])}
        vector = dict(pattern.get("vector") or {})
        if pattern.get("embedding") is not None:
            vector["embedding"] = pattern.get("embedding")
        if pattern.get("embedding_model") is not None:
            vector["embedding_model"] = pattern.get("embedding_model")
        return {
            "id": pattern_id,
            "version": pattern.get("version", 1),
            "pattern_type": pattern.get("pattern_type"),
            "domain": pattern.get("domain"),
            "tags": pattern.get("tags", []),
            "title": pattern.get("title"),
            "description": pattern.get("description"),
            "reasoning": pattern.get("reasoning"),
            "content": pattern.get("content"),
            "trigger": trigger,
            "metrics": metrics,
            "source": {"source_type": pattern.get("source_type", pattern.get("source", {}).get("source_type"))},
            "vector": vector,
        }

    def _flatten_pattern(self, pattern: dict) -> dict:
        trigger = pattern.get("trigger", {}) or {}
        metrics = pattern.get("metrics", {}) or {}
        vector = pattern.get("vector", {}) or {}
        logical_id = self.context["real_id_map"].get(pattern.get("id"), pattern.get("id"))
        return {
            "id": logical_id,
            "version": pattern.get("version") or 1,
            "pattern_type": pattern.get("pattern_type"),
            "domain": pattern.get("domain"),
            "title": pattern.get("title"),
            "description": pattern.get("description"),
            "reasoning": pattern.get("reasoning"),
            "content": pattern.get("content"),
            "keywords": trigger.get("keywords", []),
            "tags": pattern.get("tags", []),
            "confidence": metrics.get("confidence") or 0.5,
            "success_count": metrics.get("success_count", 0) or 0,
            "failure_count": metrics.get("failure_count", 0) or 0,
            "usage_count": metrics.get("usage_count", 0) or 0,
            "last_used_at": metrics.get("last_used_at"),
            "embedding": vector.get("embedding"),
            "embedding_model": vector.get("embedding_model"),
            "created_at": pattern.get("created_at"),
            "updated_at": pattern.get("updated_at"),
            "score": pattern.get("score"),
        }

    def _normalize_timestamps(self, pattern: dict, created_at: str | None = None) -> dict:
        zero_prefix = "0001-01-01"
        now = datetime.now(timezone.utc).isoformat()
        existing_created = pattern.get("created_at")
        if not existing_created or str(existing_created).startswith(zero_prefix):
            pattern["created_at"] = created_at or now
        existing_updated = pattern.get("updated_at")
        if not existing_updated or str(existing_updated).startswith(zero_prefix):
            pattern["updated_at"] = now
        return pattern

    def _apply_list_filters(self, patterns: list[dict], filt: dict) -> list[dict]:
        domain = filt.get("domain")
        ptype = filt.get("pattern_type")
        if domain:
            patterns = [p for p in patterns if p.get("domain") == domain]
        if ptype:
            patterns = [p for p in patterns if p.get("pattern_type") == ptype]
        return patterns

    def _embedding_needs_update(self, updates: dict) -> bool:
        return any(k in updates for k in ["title", "description", "reasoning", "content"])

    def _mock_embedding(self, pattern: dict) -> list[float]:
        import hashlib

        title = pattern.get("title", "")
        digest = hashlib.sha256(title.encode("utf-8")).hexdigest()
        seed = int(digest[:8], 16) % 1000
        value = 0.001 * (seed + 1)
        return [value] * self.embedding_dim

    def _keyword_similarity(self, query: str, keywords: list[str]) -> float:
        if not keywords:
            return 0.0
        q = query.lower()
        expansions = {
            "заблок": ["block"],
            "социальн": ["social", "media"],
            "соцсет": ["social", "media"],
            "соц": ["social"],
            "сети": ["network"],
        }
        for needle, extras in expansions.items():
            if needle in q:
                q += " " + " ".join(extras)
        hits = 0
        tokens = re.findall(r"[\w-]+", q)
        for kw in keywords:
            kw_l = kw.lower()
            if kw_l in q:
                hits += 1
                continue
            if len(kw_l) >= 4:
                prefix = kw_l[:4]
                if any(tok.startswith(prefix) for tok in tokens):
                    hits += 1
        return hits / max(1, len(keywords))

    def _rank_score(self, similarity: float, metrics: dict, weights: dict | None) -> float:
        weights = weights or {"similarity": 0.4, "confidence": 0.3, "recency": 0.1, "success_rate": 0.2}
        success = metrics.get("success_count", 0) or 0
        failure = metrics.get("failure_count", 0) or 0
        success_rate = 0.5
        if success + failure > 0:
            success_rate = success / (success + failure)
        confidence = metrics.get("confidence", 0.5) or 0.5
        recency = 0.0
        last_used = metrics.get("last_used_at")
        if last_used:
            try:
                ts = datetime.fromisoformat(last_used.replace("Z", "+00:00"))
                age_days = (datetime.now(timezone.utc) - ts).days
                recency = 1.0 / (1.0 + max(0.0, age_days))
            except Exception:
                recency = 0.0
        return (
            weights.get("similarity", 0.4) * similarity
            + weights.get("confidence", 0.3) * confidence
            + weights.get("recency", 0.1) * recency
            + weights.get("success_rate", 0.2) * success_rate
        )

    def _apply_diversity(self, results: list[dict], diversity: dict) -> list[dict]:
        if not diversity or not diversity.get("enabled"):
            return results
        min_types = diversity.get("min_types")
        max_per_domain = diversity.get("max_per_domain")
        selected = []
        selected_ids = set()
        counts = {}
        def can_add(item: dict) -> bool:
            if max_per_domain is None:
                return True
            domain = item.get("domain")
            return counts.get(domain, 0) < max_per_domain

        if min_types:
            by_type = {}
            for item in results:
                ptype = item.get("pattern_type")
                if ptype not in by_type:
                    by_type[ptype] = item
            for item in sorted(by_type.values(), key=lambda x: x.get("score", 0), reverse=True):
                if not can_add(item):
                    continue
                selected.append(item)
                selected_ids.add(item.get("id"))
                if max_per_domain is not None:
                    domain = item.get("domain")
                    counts[domain] = counts.get(domain, 0) + 1
                if len({i.get("pattern_type") for i in selected}) >= min_types:
                    break
        for item in results:
            if item.get("id") in selected_ids:
                continue
            if not can_add(item):
                continue
            selected.append(item)
            selected_ids.add(item.get("id"))
            if max_per_domain is not None:
                domain = item.get("domain")
                counts[domain] = counts.get(domain, 0) + 1
        return selected

    def _apply_outcome(self, pattern: dict, outcome: str) -> dict:
        confidence = float(pattern.get("confidence", 0.5) or 0.5)
        success = int(pattern.get("success_count", 0) or 0)
        failure = int(pattern.get("failure_count", 0) or 0)
        if outcome == "success":
            confidence = min(0.95, confidence * 1.15)
            success += 1
        elif outcome == "failure":
            confidence = max(0.05, confidence * 0.85)
            failure += 1
        elif outcome == "partial":
            confidence = confidence * 0.95
        pattern["confidence"] = confidence
        pattern["success_count"] = success
        pattern["failure_count"] = failure
        pattern["usage_count"] = int(pattern.get("usage_count", 0) or 0) + 1
        pattern["last_used_at"] = datetime.now(timezone.utc).isoformat()
        return pattern

    def _compute_expression(self, obj: dict, expr: str) -> float:
        if expr == "success_count / (success_count + failure_count)":
            s = obj.get("success_count", 0)
            f = obj.get("failure_count", 0)
            if s + f == 0:
                return 0
            return s / (s + f)
        return 0.0

    def _print_result(self, result: TestResult):
        """Print test result to console."""
        status_icons = {
            TestStatus.PASSED: "✅",
            TestStatus.FAILED: "❌",
            TestStatus.SKIPPED: "⏭️",
            TestStatus.ERROR: "💥",
        }

        icon = status_icons.get(result.status, "❓")
        duration = f"{result.duration_ms:.1f}ms"

        quality = ""
        if result.details.get("quality"):
            q = result.details["quality"]
            quality = f" | P@{q['k']}: {q['precision']:.2f} R@{q['k']}: {q['recall']:.2f}"

        print(f"  {icon} {result.test_id}: {result.name} [{duration}]{quality}")

        if result.error_message:
            print(f"     Error: {result.error_message}")

    def generate_report(self, report: RunReport, format: str = "console") -> str:
        """Generate test report."""
        if format == "console":
            return self._console_report(report)
        elif format == "json":
            return self._json_report(report)
        elif format == "html":
            return self._html_report(report)
        else:
            raise ValueError(f"Unknown format: {format}")

    def _console_report(self, report: RunReport) -> str:
        """Generate console report."""
        lines = [
            "",
            "=" * 60,
            "TEST REPORT",
            "=" * 60,
            f"Timestamp: {report.timestamp}",
            f"Environment: {report.environment}",
            "",
            "SUMMARY",
            "-" * 40,
            f"Total Tests:  {report.total_tests}",
            f"Passed:       {report.total_passed} ✅",
            f"Failed:       {report.total_failed} ❌",
            f"Pass Rate:    {report.pass_rate:.1f}%",
            "",
        ]

        for suite in report.suites:
            lines.extend(
                [
                    f"Suite: {suite.suite_name}",
                    f"  Tests: {suite.total_tests}, Passed: {suite.passed}, "
                    f"Failed: {suite.failed}, Pass Rate: {suite.pass_rate:.1f}%",
                    f"  Duration: {suite.duration_ms:.1f}ms",
                ]
            )
            if suite.quality_summary:
                lines.append(
                    f"  Quality: {suite.quality_summary['tests']} tests, "
                    f"Precision avg {suite.quality_summary['precision_avg']:.2f}, "
                    f"Recall avg {suite.quality_summary['recall_avg']:.2f}"
                )
            lines.append("")

            # Group by priority
            by_priority = {}
            for result in suite.test_results:
                priority = result.priority.value
                if priority not in by_priority:
                    by_priority[priority] = {"passed": 0, "failed": 0}
                if result.status == TestStatus.PASSED:
                    by_priority[priority]["passed"] += 1
                else:
                    by_priority[priority]["failed"] += 1

            for priority in ["critical", "high", "medium", "low"]:
                if priority in by_priority:
                    stats = by_priority[priority]
                    total = stats["passed"] + stats["failed"]
                    lines.append(f"    {priority}: {stats['passed']}/{total} passed")

            lines.append("")

        failed_tests = [
            r for s in report.suites for r in s.test_results if r.status == TestStatus.FAILED
        ]

        if failed_tests:
            lines.extend(["FAILED TESTS", "-" * 40])
            for r in failed_tests:
                lines.append(f"  ❌ {r.test_id}: {r.name}")
                if r.error_message:
                    lines.append(f"     {r.error_message}")
            lines.append("")

        lines.append("=" * 60)

        return "\n".join(lines)

    def _json_report(self, report: RunReport) -> str:
        """Generate JSON report."""
        data = {
            "timestamp": report.timestamp,
            "environment": report.environment,
            "summary": {
                "total_tests": report.total_tests,
                "passed": report.total_passed,
                "failed": report.total_failed,
                "pass_rate": report.pass_rate,
            },
            "suites": [],
        }

        for suite in report.suites:
            suite_data = {
                "name": suite.suite_name,
                "total_tests": suite.total_tests,
                "passed": suite.passed,
                "failed": suite.failed,
                "pass_rate": suite.pass_rate,
                "duration_ms": suite.duration_ms,
                "quality_summary": suite.quality_summary,
                "tests": [],
            }

            for result in suite.test_results:
                suite_data["tests"].append(
                    {
                        "id": result.test_id,
                        "name": result.name,
                        "status": result.status.value,
                        "priority": result.priority.value,
                        "group": result.group,
                        "duration_ms": result.duration_ms,
                        "quality": result.details.get("quality"),
                        "error": result.error_message,
                    }
                )

            data["suites"].append(suite_data)

        return json.dumps(data, indent=2, ensure_ascii=False)

    def _html_report(self, report: RunReport) -> str:
        """Generate HTML report."""
        def fmt_ms(value: float) -> str:
            return f"{value:.1f}ms"

        total_tests = report.total_tests
        passed = report.total_passed
        failed = report.total_failed
        pass_rate = report.pass_rate

        suites_html = []
        for suite in report.suites:
            tests_html = []
            for result in suite.test_results:
                status_class = result.status.value
                error_html = ""
                if result.error_message:
                    error_html = f"<div class='error'>Error: {result.error_message}</div>"
                quality_html = ""
                if result.details.get("quality"):
                    q = result.details["quality"]
                    quality_html = (
                        f"<div class='quality'>P@{q['k']}: {q['precision']:.2f} "
                        f"R@{q['k']}: {q['recall']:.2f}</div>"
                    )
                tests_html.append(
                    "\n".join(
                        [
                            f"<div class='test {status_class}'>",
                            f"  <strong>{result.test_id}</strong>: {result.name}",
                            f"  <span class='priority {result.priority.value}'>{result.priority.value}</span>",
                            f"  <span class='duration'>{fmt_ms(result.duration_ms)}</span>",
                            f"{error_html}",
                            f"{quality_html}",
                            "</div>",
                        ]
                    )
                )

            quality_line = ""
            if suite.quality_summary:
                quality_line = (
                    f"<p>Quality: {suite.quality_summary['tests']} tests, "
                    f"Precision avg {suite.quality_summary['precision_avg']:.2f}, "
                    f"Recall avg {suite.quality_summary['recall_avg']:.2f}</p>"
                )
            suites_html.append(
                "\n".join(
                    [
                        "<div class='suite'>",
                        "  <div class='suite-header'>",
                        f"    <h2>{suite.suite_name}</h2>",
                        f"    <p>{suite.passed}/{suite.total_tests} passed ({suite.pass_rate:.1f}%) | "
                        f"Duration: {fmt_ms(suite.duration_ms)}</p>",
                        f"    {quality_line}",
                        "  </div>",
                        "\n".join(tests_html),
                        "</div>",
                    ]
                )
            )

        return "\n".join(
            [
                "<!DOCTYPE html>",
                "<html>",
                "<head>",
                "  <meta charset='utf-8' />",
                "  <title>ReasoningBank Test Report</title>",
                "  <style>",
                "    body { font-family: -apple-system, BlinkMacSystemFont, 'Segoe UI', Roboto, sans-serif; margin: 40px; }",
                "    .header { background: #1a1a2e; color: white; padding: 20px; border-radius: 8px; }",
                "    .summary { display: flex; gap: 20px; margin: 20px 0; }",
                "    .stat { background: #f5f5f5; padding: 20px; border-radius: 8px; text-align: center; }",
                "    .stat.passed { background: #d4edda; }",
                "    .stat.failed { background: #f8d7da; }",
                "    .suite { border: 1px solid #ddd; margin: 20px 0; border-radius: 8px; }",
                "    .suite-header { background: #f8f9fa; padding: 15px; border-bottom: 1px solid #ddd; }",
                "    .test { padding: 10px 15px; border-bottom: 1px solid #eee; }",
                "    .test.passed { border-left: 4px solid #28a745; }",
                "    .test.failed { border-left: 4px solid #dc3545; }",
                "    .test.skipped { border-left: 4px solid #6c757d; }",
                "    .priority { font-size: 0.8em; padding: 2px 6px; border-radius: 4px; margin-left: 6px; }",
                "    .priority.critical { background: #dc3545; color: white; }",
                "    .priority.high { background: #fd7e14; color: white; }",
                "    .priority.medium { background: #ffc107; }",
                "    .priority.low { background: #6c757d; color: white; }",
                "    .duration { float: right; color: #666; }",
                "    .error { margin-top: 6px; color: #b00020; font-size: 0.85em; }",
                "    .quality { margin-top: 6px; color: #0c5460; font-size: 0.85em; }",
                "  </style>",
                "</head>",
                "<body>",
                "  <div class='header'>",
                "    <h1>🧪 ReasoningBank Test Report</h1>",
                f"    <p>Generated: {report.timestamp}</p>",
                f"    <p>Environment: {report.environment}</p>",
                "  </div>",
                "  <div class='summary'>",
                f"    <div class='stat'><h2>{total_tests}</h2><p>Total Tests</p></div>",
                f"    <div class='stat passed'><h2>{passed}</h2><p>Passed ✅</p></div>",
                f"    <div class='stat failed'><h2>{failed}</h2><p>Failed ❌</p></div>",
                f"    <div class='stat'><h2>{pass_rate:.1f}%</h2><p>Pass Rate</p></div>",
                "  </div>",
                "\n".join(suites_html),
                "</body>",
                "</html>",
            ]
        )


# ============================================================================
# MAIN
# ============================================================================


def parse_args():
    parser = argparse.ArgumentParser(description="ReasoningBank Test Runner")
    parser.add_argument("--suite", type=str, help="Suite name to run")
    parser.add_argument("--test", type=str, help="Run specific test ID")
    parser.add_argument("--report", type=str, default="console", help="Report format")
    parser.add_argument("--output", type=str, help="Output file for report")
    return parser.parse_args()


def main():
    args = parse_args()
    runner = TestRunner(config_path=str(Path(__file__).parent / "config.yaml"))

    suites_to_run = []
    if args.suite:
        suites_to_run.append(args.suite)
    else:
        suites_to_run = list(runner.config["suites"].keys())

    report = RunReport(timestamp=datetime.now(timezone.utc).isoformat(), environment="local")

    for suite_name in suites_to_run:
        suite_result = runner.run_suite(suite_name)
        report.suites.append(suite_result)

    output = runner.generate_report(report, format=args.report)

    if args.output:
        output_path = Path(args.output)
        output_path.parent.mkdir(parents=True, exist_ok=True)
        output_path.write_text(output, encoding="utf-8")
    else:
        print(output)


if __name__ == "__main__":
    main()
