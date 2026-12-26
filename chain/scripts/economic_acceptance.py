"""Require explicit uncached top-level Go test passes in one CI log.

This is a test-execution check, not a production audit or consensus proof.
The caller must also require a successful go test exit status.
"""
import json
import sys

PREFIX = "github.com/xpective/inpinity-pyramid/chain/"
REQUIRED = {
    (PREFIX + package, test)
    for package, test in (
        ("app", "TestNativeHybridUINPIAtomicWriter"),
        ("app", "TestRegularNativeReleaseBlockLifecycle"),
        ("app", "TestRegularNativeReleaseBlockLifecycle/committed-vault-route"),
        ("app", "TestSignedNativeDraftFundingRecovery"),
        ("app", "TestNativeDenomInventoryBounds"),
        ("offchain/monetary", "TestNativeHybridEntitlementLifecycle"),
        ("x/monetary/keeper", "TestDynamicHeaderRotationReview"),
        ("x/monetary/replay", "TestCompactSDKGasReview"),
        ("x/monetary/replay", "TestCompactBatchAggregateBudget"),
        ("x/monetary/replay", "TestOwnerFullPayloadRecovery"),
        ("x/monetary/replay", "TestOwnerGenerationRecovery"),
        ("x/monetary/replay", "TestOwnerGenerationChainRecovery"),
        ("x/monetary/replay", "TestCompactSDKBatchGasReview"),
        ("x/monetary/replay", "TestCompactBlockCapacity"),
        ("x/monetary/replay", "TestCompactBlockCapacitySDKReview"),
        ("x/monetary/replay", "TestCompactClusteredCongestion"),
        ("x/monetary/keeper", "TestValidatorVaultAtomicRouteFixture"),
    )
}


def verify(lines, required=REQUIRED):
    started, passed, package_pass = set(), set(), set()
    packages = {package for package, _ in required}
    for line in lines:
        event = json.loads(line)
        if not isinstance(event, dict):
            raise ValueError("invalid Go test event")
        action = event.get("Action")
        package = event.get("Package")
        test = event.get("Test")
        if action in ("fail", "build-fail"):
            raise ValueError(f"failed Go test: {package} {test}")
        if package in packages and not test and action == "output" and "(cached)" in event.get("Output", ""):
            raise ValueError(f"cached required package: {package}")
        if package in packages and not test and action == "pass":
            if package in package_pass:
                raise ValueError(f"duplicate package result: {package}")
            package_pass.add(package)
        pair = (package, test)
        if pair not in required:
            continue
        if action == "skip":
            raise ValueError(f"required test skipped: {pair}")
        if action == "run":
            if pair in started:
                raise ValueError(f"duplicate required test run: {pair}")
            started.add(pair)
        if action == "pass":
            if pair not in started or pair in passed:
                raise ValueError(f"invalid required pass: {pair}")
            passed.add(pair)
    if passed != required or package_pass != packages:
        raise ValueError(f"missing test passes: {sorted(required - passed)}; missing package passes: {sorted(packages - package_pass)}")
    return sorted(passed)


if __name__ == "__main__":
    with open(sys.argv[1], encoding="utf-8") as source:
        for package, test in verify(source):
            print(f"PASS {package}: {test}")
