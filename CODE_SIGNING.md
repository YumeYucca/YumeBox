# Code signing policy

Free code signing provided by [SignPath.io](https://about.signpath.io/), certificate by [SignPath Foundation](https://signpath.org/).

## Windows signing status

**Production signing through SignPath Foundation is pending.** We have [tested signing](https://github.com/YumeYucca/YumeBox/actions/runs/52348553640) for the Windows x64 build of `YumeBox.exe`. The test certificate is self-signed. Do not install it as a trusted root.

The [test workflow](.github/workflows/signpath-test.yml) builds from the `Moe` branch on GitHub-hosted runners. It verifies that the ZIP contains only `YumeBox.exe` and that the executable matches the build output before submitting it to SignPath. The workflow checks the returned file's version and Authenticode signature before uploading it as a test artifact.

We only submit Windows binaries maintained by YumeBox to SignPath for signing. Third-party binaries such as `mihomo-alpha.exe` may be bundled with YumeBox, but we do not sign them with the Foundation certificate.

## Responsibilities

| Role | Responsible person | Responsibility |
| --- | --- | --- |
| Committer | [@YumeYuka](https://github.com/YumeYuka) | Maintains the source code and build workflows used for signing. |
| Reviewer | [@YumeYuka](https://github.com/YumeYuka) | Reviews changes from other contributors before merging them. |
| Release signing approver | [@YumeYuka](https://github.com/YumeYuka) | Checks the source revision, build origin and files to be signed, then manually approves or rejects each production signing request in SignPath. |

## Privacy

See the [YumeBox privacy policy](PRIVACY_POLICY.md). The Windows client can contact the following services, which can see the IP address used for each connection.

- Updates and downloads use the YumeBox update service and [GitHub](https://docs.github.com/en/site-policy/privacy-policies/github-general-privacy-statement).
- Connectivity tests can contact [ByteDance](https://lf3-static.bytednsdoc.com/obj/eden-cn/shjpmmv_ljuhklafi/ljhwZthlaukjlkulzlp/files/PrivacyPolicy_ByteDance.com.pdf), [Bilibili](https://www.bilibili.com/blackboard/privacy-pc.html), GitHub and [Google](https://policies.google.com/privacy).
- Public IP lookups use [IP.SB](https://ip.sb/privacy-policy/). Proxy group icons can load from [jsDelivr](https://www.jsdelivr.com/terms/privacy-policy).

Your configuration determines which subscription providers, proxies and DNS resolvers the client contacts. Their privacy policies apply to those connections.
