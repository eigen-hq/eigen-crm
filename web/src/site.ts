// The company's website is most often what follows the @, unless the address is with one of the large providers.
export const siteOf = (mail: string) => {
  const at = mail.split("@")[1] ?? "";
  return /^(gmail|outlook|hotmail|gmx|web|t-online|icloud|yahoo|proton)/.test(at) ? "" : at;
};
