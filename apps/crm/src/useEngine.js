import { useEffect, useRef, useState } from "react";
import { watchEngine } from "./engine.ts";

/** The Skip Tracing engine as a page sees it: null while first asking, then whether it answers; and a way to ask again now. */
export function useEngine() {
  const [engine, setEngine] = useState(null);
  const watch = useRef(null);
  useEffect(() => {
    watch.current = watchEngine(setEngine);
    return () => watch.current.stop();
  }, []);
  return [engine, () => watch.current?.retry()];
}
