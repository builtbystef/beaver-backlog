type Props = { id: string };

// Task detail: edit form with a save button. The body is a plain textarea
// of raw markdown with a toggle to a react-markdown preview; it is never
// re-serialized.
export function TaskDetail({ id }: Props) {
  // TODO: load via getTask, save via updateTask with the version token.
  return <main className="p-4">Task {id}</main>;
}
