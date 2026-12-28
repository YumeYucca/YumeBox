export const CodeSigningPolicyLink = ({ locale }) => {
  const label = {
    "zh-Hans": "代码签名政策",
    en: "Code signing policy",
    ja: "コード署名ポリシー",
    ru: "Политика подписи кода",
  }[locale];
  return <a href="https://github.com/YumeYucca/YumeBox/blob/Moe/CODE_SIGNING.md" title="Code signing policy">{label}</a>;
};
