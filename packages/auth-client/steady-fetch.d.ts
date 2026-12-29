/** fetch for a slow or dropping connection: the same request is on its way only once, a read is tried again, and a silent line is given up. */
export function steadyFetch(url: string | URL, init?: RequestInit, options?: { quiet?: number; fetchImpl?: typeof fetch; pause?: number }): Promise<Response>;
