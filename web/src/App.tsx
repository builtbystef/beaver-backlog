import { useEffect, useState } from "react";

import { Board } from "./views/Board";
import { List } from "./views/List";
import { TaskDetail } from "./views/TaskDetail";

// Filters, sort and the current view live in the URL query string so
// views are bookmarkable. Nothing is stored server-side.
function useSearchParams(): URLSearchParams {
  const [params, setParams] = useState(() => new URLSearchParams(location.search));
  useEffect(() => {
    const onPop = () => setParams(new URLSearchParams(location.search));
    addEventListener("popstate", onPop);
    return () => removeEventListener("popstate", onPop);
  }, []);
  return params;
}

export function App() {
  const params = useSearchParams();
  const task = params.get("task");
  const view = params.get("view") ?? "board";

  if (task) return <TaskDetail id={task} />;
  return view === "list" ? <List /> : <Board />;
}
