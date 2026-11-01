// Fundamentação (034-B) e IA Jurídica (034-C) ainda não estão no NM 2.0
export function AbaIndisponivel({ titulo }: { titulo: string }) {
  return (
    <div className="rounded-lg border border-dashed p-6">
      <p className="text-sm font-medium">{titulo}</p>
      <p className="mt-1 text-sm text-muted-foreground">Ainda não disponível.</p>
    </div>
  );
}
