import type { Minuta } from "../api/minuta";

const ETAPAS: Record<NonNullable<Minuta["etapa"]>, string> = {
  fatos: "Lendo os documentos e separando os fatos do caso",
  estrutura: "Montando a estrutura da peça pelo modelo",
  redacao: "Redigindo o texto da peça",
};

export function EtapaDaGeracao({ etapa }: { etapa: Minuta["etapa"] }) {
  if (etapa === undefined) return <>Ela abre aqui sozinha quando ficar pronta.</>;
  const ordem = Object.keys(ETAPAS).indexOf(etapa) + 1;
  return (
    <span aria-live="polite">
      Passo {ordem} de 3: {ETAPAS[etapa]}. Ela abre aqui sozinha quando ficar pronta.
    </span>
  );
}

// o que entrou na geração: estilo do advogado e as orientações aplicadas
export function SobreAGeracao({ minuta }: { minuta: Minuta }) {
  const habilidades = minuta.habilidades ?? [];
  return (
    <div className="flex flex-wrap items-baseline gap-x-4 gap-y-1 text-xs text-muted-foreground">
      {minuta.estilo === "proprio" && <span>Estilo: seu</span>}
      {minuta.estilo === "neutro" && <span>Estilo neutro (envie 3 peças suas)</span>}
      {habilidades.length > 0 && (
        <span>
          Orientações usadas:{" "}
          {habilidades
            .map((h) => (h.origem === "modelo" ? `${h.nome} (do modelo)` : h.nome))
            .join(", ")}
        </span>
      )}
    </div>
  );
}
