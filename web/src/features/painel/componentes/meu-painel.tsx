import { PainelEmpresarial } from "./painel-empresarial";

export function MeuPainel({ ambiente }: { ambiente: "juridico" | "empresarial" }) {
  if (ambiente === "empresarial") return <PainelEmpresarial />;
  return (
    <main className="h-full overflow-y-auto p-4">
      <h1 className="text-lg font-semibold">Meu Painel</h1>
      <p className="mt-2 max-w-md text-sm text-muted-foreground">
        Audiências, prazos e processos do Jurídico entram na próxima parte.
      </p>
    </main>
  );
}
