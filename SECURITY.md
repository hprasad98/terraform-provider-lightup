# Security policy

## Reporting a vulnerability

Please do not open a public issue for a security problem.

Use GitHub's private vulnerability reporting: go to the **Security** tab of this
repository and choose **Report a vulnerability**.

You can expect a first reply within 7 days. This is a volunteer project, so
fixes are made on a best-effort basis.

## Handling credentials

- Never put a refresh token, API key or `.tfvars` file in an issue, pull request
  or example. Use environment variables or a secrets manager.
- If you committed a token by mistake, revoke it in Lightup first, then remove
  it from the repository.
