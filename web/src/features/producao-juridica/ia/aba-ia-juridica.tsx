import { Balao } from "./balao";
import { Escrita } from "./escrita";
import { useConversa } from "./use-conversa";

export function AbaIaJuridica() {
  const c = useConversa();
  return (
    <section className="flex h-[calc(100vh-19rem)] min-h-[420px] flex-col rounded-lg border">
      <div className="min-h-0 flex-1 space-y-4 overflow-y-auto p-4">
        {c.mensagens.length === 0 ? <Inicio /> : c.mensagens.map((m, i) => <Balao key={i} m={m} />)}
        {c.pensando && <p className="text-xs text-muted-foreground">Pensando…</p>}
      </div>
      {c.aviso !== null && (
        <p role="alert" className="mx-4 mb-2 text-sm text-destructive">
          {c.aviso}
        </p>
      )}
      <Escrita c={c} />
    </section>
  );
}

function Inicio() {
  return (
    <div className="flex h-full flex-col items-center justify-center gap-1 px-6 text-center">
      <p className="text-sm font-medium">IA Jurídica</p>
      <p className="max-w-sm text-sm text-muted-foreground">
        Tire dúvidas sobre um caso, anexe uma sentença para resumir, peça para melhorar a redação de
        uma peça. Ela consulta os sites oficiais (Planalto, tribunais) e mostra as fontes.
      </p>
    </div>
  );
}
