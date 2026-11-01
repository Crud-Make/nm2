import type { ItemBarema } from "../rotulos";

// a observação abre ao clicar e grava ao sair do campo, como no NM ONE
export function Observacao(p: {
  item: ItemBarema;
  anotando: boolean;
  aoAbrir: () => void;
  aoSalvar: (texto: string) => void;
}) {
  if (p.anotando) {
    return (
      <textarea
        autoFocus
        aria-label={`Observação de ${p.item.rotulo}`}
        defaultValue={p.item.observacao ?? ""}
        placeholder="Observação sobre este item..."
        maxLength={1000}
        className="mt-1.5 min-h-[60px] w-full rounded-md border border-input bg-card p-2 text-xs"
        onBlur={(e) => p.aoSalvar(e.target.value)}
      />
    );
  }
  if ((p.item.observacao ?? "") === "") return null;
  return (
    <button
      type="button"
      onClick={p.aoAbrir}
      className="mt-1 block text-left text-[11px] text-muted-foreground italic hover:text-foreground"
    >
      “{p.item.observacao}”
    </button>
  );
}
