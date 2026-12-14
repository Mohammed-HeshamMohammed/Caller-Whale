/** One name for one ask of one page, whatever order its parameters are in. */
export const pageKey = (name: string, params: Record<string, any> = {}) =>
  name + "?" + Object.keys(params).sort().filter(key => params[key] !== "" && params[key] != null).map(key => key + "=" + encodeURIComponent(params[key])).join("&");
