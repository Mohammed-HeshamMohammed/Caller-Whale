import { Component } from "react";
import { Button, Empty } from "./ui.jsx";

// A page whose code a newer version of the app replaced on the server cannot be loaded any more.
const isOldCode = error => /dynamically imported module|importing a module script|loading (css )?chunk|preload css/i.test(String(error?.message || ""));

/** Keeps an error in one part of the app from blanking all of it: the part says so, and the rest (a call, changes not sent yet) goes on.
 * `quiet`: a part that is only extra on the screen, which disappears instead. */
export class ErrorBoundary extends Component {
  state = { error: null };
  static getDerivedStateFromError(error) {
    return { error };
  }
  componentDidCatch(error) {
    window.reportError?.(error); // to the service's log, like any other error (error-report.js)
  }
  render() {
    const { error } = this.state;
    if (!error) return this.props.children;
    if (this.props.quiet) return null;
    const old = isOldCode(error);
    return (
      <div role="alert">
        <Empty
          title={old ? "This page has a newer version" : "This page did not open"}
          action={
            <div className="row">
              {!old && <Button variant="primary" onClick={() => this.setState({ error: null })}>Try again</Button>}
              <Button variant={old ? "primary" : ""} onClick={() => window.location.reload()}>Reload Caller Whale</Button>
            </div>
          }
        >
          {old ? "Reload to get it." : "Something went wrong here. Your records are safe, and the other pages still work."}
        </Empty>
      </div>
    );
  }
}
