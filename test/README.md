go-github tests
===============

This directory contains additional test suites beyond the unit tests already in
[../github](../github). Whereas the unit tests run very quickly (since they
don't make any network calls) and are run by Travis on every commit, the tests
in this directory are only run manually.

The test packages are:

integration
-----------

This will exercise the entire go-github library (or at least as much as is
practical) against the live GitHub API. These tests will verify that the
library is properly coded against the actual behavior of the API, and will
(hopefully) fail upon any incompatible change in the API.

Because these tests are running using live data, there is a much higher
probability of false positives in test failures due to network issues, test
data having been changed, etc.

These tests send real network traffic to the GitHub API and will exhaust the
default unregistered rate limit (60 requests per hour) very quickly.

The tests can be run in three modes, depending on the environment variables
that are set:

1. **Without a token**, only the tests that read public data run:

        go test -v -tags=integration ./integration

2. **With a token** in `GITHUB_AUTH_TOKEN`, the tests that read data of the
   token's owner run too. Nothing is created, changed or deleted:

        GITHUB_AUTH_TOKEN=XXX go test -v -tags=integration ./integration

3. **With a token and `GITHUB_TEST_WRITE=true`**, the tests that modify data run
   as well:

        GITHUB_AUTH_TOKEN=XXX GITHUB_TEST_WRITE=true go test -v -tags=integration ./integration

   These tests change the account that owns the token. They:

   - create repositories named `test-<random number>`, star and watch them,
     edit them, protect their default branch, add autolinks, and delete them
     when the test ends, even if it fails;
   - change the profile location, and set it back to the original value;
   - add an email address `test-<random number>@example.com`, and remove it;
   - add an SSH key, and remove it.

   It is **strongly** recommended to run them only with a dedicated test
   account. If a test is interrupted, check for leftover `test-` repositories,
   email addresses and keys.

With a classic personal access token, the read-only tests need the
`user:email` and `read:public_key` scopes to list the token owner's email
addresses and SSH keys (without them, GitHub returns `404 Not Found`). The
write tests need the `repo`, `delete_repo`, `user` and `admin:public_key`
scopes.

Some tests need more environment variables, and are skipped without them:

- `GITHUB_OWNER`: the owner of the repositories that the write tests create,
  such as an organization. By default, they are owned by the user identified
  by the token.
- `GITHUB_TEST_ORG`: an organization for the audit log and Projects tests. The
  token needs the `read:audit_log` and `read:project` scopes.
- `GITHUB_TEST_USER`: a user for the Projects tests.

Additionally there are a set of integration tests for the Authorizations API.
These tests require a GitHub user (username and password), and also that a
[GitHub Application](https://github.com/settings/applications/new) (with
attendant Client ID and Client Secret) be available. Then, to execute just the
Authorization tests:

    GITHUB_USERNAME='<GH_USERNAME>' GITHUB_PASSWORD='<GH_PASSWORD>' GITHUB_CLIENT_ID='<CLIENT_ID>' GITHUB_CLIENT_SECRET='<CLIENT_SECRET>' go test -v -tags=integration -run=Authorizations ./integration

If some or all of these environment variables are not available, certain of the
Authorization integration tests will be skipped. Resetting and revoking the token
also needs `GITHUB_TEST_WRITE=true`.
