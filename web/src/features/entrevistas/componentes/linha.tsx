export function Linha({ termo, valor }: { termo: string; valor: string }) {
  return (
    <>
      <dt className="text-muted-foreground">{termo}</dt>
      <dd className="min-w-0 break-words">{valor}</dd>
    </>
  );
}
