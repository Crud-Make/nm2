import { modoDe, textoDaAderencia, textoDoEstilo } from "../../formatacao";
import type { Minuta } from "../api/minuta";

type Etapa = NonNullable<Minuta["etapa"]>;

const FATOS = "Lendo os documentos e separando os fatos do caso";

// a minuta faz fatos → estrutura → redação; a análise, fatos → parecer (na etapa de redação)
const PASSOS: Record<"minuta" | "analise", [Etapa, string][]> = {
  minuta: [
    ["fatos", FATOS],
    ["estrutura", "Montando a estrutura da peça pelo modelo"],
    ["redacao", "Redigindo o texto da peça"],
  ],
  analise: [
    ["fatos", FATOS],
    ["redacao", "Escrevendo o parecer"],
  ],
};

export function EtapaDaGeracao({ minuta }: { minuta: Pick<Minuta, "modo" | "etapa"> }) {
  const { etapa } = minuta;
  if (etapa === undefined) return <>Ela abre aqui sozinha quando ficar pronta.</>;
  const passos = PASSOS[modoDe(minuta) === "analise" ? "analise" : "minuta"];
  const ordem = passos.findIndex(([e]) => e === etapa);
  const passo = passos[ordem];
  if (passo === undefined) return <>Ela abre aqui sozinha quando ficar pronta.</>;
  return (
    <span aria-live="polite">
      Passo {ordem + 1} de {passos.length}: {passo[1]}. Ela abre aqui sozinha quando ficar pronta.
    </span>
  );
}

// o que entrou na geração: estilo ou perfil do advogado, a aderência ao modelo e as orientações aplicadas
export function SobreAGeracao({ minuta }: { minuta: Minuta }) {
  const habilidades = minuta.habilidades ?? [];
  const estilo = textoDoEstilo(minuta);
  const aderencia = textoDaAderencia(minuta);
  return (
    <div className="flex flex-wrap items-baseline gap-x-4 gap-y-1 text-xs text-muted-foreground">
      {estilo !== undefined && <span>{estilo}</span>}
      {aderencia !== undefined && <span>{aderencia}</span>}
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
