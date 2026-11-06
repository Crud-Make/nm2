// o erro fica perto do campo, não em toast (rules/telas.md)
export function ErroPerto({ texto }: { texto: string | undefined }) {
  if (texto === undefined) return null;
  return (
    <p role="alert" className="text-sm text-destructive">
      {texto}
    </p>
  );
}
