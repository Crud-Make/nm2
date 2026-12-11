export interface AvisoOk {
  tipo: "ok";
  texto: string;
  // classificar não tem volta: a primeira decisão vale (spec 036, item 20)
  aoDesfazer?: () => void;
}

interface AvisoErro {
  tipo: "erro";
  texto: string;
}

export type Aviso = AvisoOk | AvisoErro;

export function AvisoDeMover(p: { aviso: Aviso; pendente: boolean; aoFechar: () => void }) {
  const erro = p.aviso.tipo === "erro";
  return (
    <div
      role={erro ? "alert" : "status"}
      className="fixed bottom-4 left-1/2 z-20 flex -translate-x-1/2 items-center gap-3 rounded-lg border bg-card px-3 py-2 text-sm shadow-flutuante"
    >
      <span className={erro ? "text-destructive" : undefined}>{p.aviso.texto}</span>
      {p.aviso.tipo === "ok" && p.aviso.aoDesfazer !== undefined && (
        <button
          type="button"
          disabled={p.pendente}
          onClick={p.aviso.aoDesfazer}
          className="font-medium text-canal-acento disabled:opacity-60"
        >
          Desfazer
        </button>
      )}
      <button type="button" onClick={p.aoFechar} className="text-muted-foreground">
        Fechar
      </button>
    </div>
  );
}
