import type { ModeloDePeca } from "../api/arquivos";
import type { Aderencia } from "../api/minutas";
import { NOMES_DA_ADERENCIA } from "../formatacao";
import { Grupo } from "./opcoes-da-geracao";

const DOCX =
  "application/vnd.openxmlformats-officedocument.wordprocessingml.document";

// o Molde troca trechos dentro do .docx do modelo: modelo em PDF não serve (spec 056, item 14)
export const aceitaMolde = (modelo: ModeloDePeca | undefined): boolean =>
  modelo?.arquivo.mime === DOCX;

// trocar o modelo para um sem .docx tira o Molde; sem modelo, volta ao padrão
export function aderenciaDoModelo(
  modelo: ModeloDePeca | undefined,
  atual: Aderencia,
): Aderencia {
  if (modelo === undefined) return "rigoroso";
  return atual === "molde" && !aceitaMolde(modelo) ? "rigoroso" : atual;
}

const ADERENCIAS: { valor: Aderencia; rotulo: string; frase: string }[] = [
  {
    valor: "flexivel",
    rotulo: NOMES_DA_ADERENCIA.flexivel,
    frase: "O modelo é só referência de estilo",
  },
  {
    valor: "rigoroso",
    rotulo: NOMES_DA_ADERENCIA.rigoroso,
    frase: "Segue a estrutura do modelo",
  },
  {
    valor: "molde",
    rotulo: NOMES_DA_ADERENCIA.molde,
    frase: "Muda só o necessário e mantém a formatação do .docx",
  },
];

// Flexível | Rigoroso | Molde no passo Modelo (spec 056, item 13); o Molde só com modelo .docx
export function EscolhaDaAderencia({
  modelo,
  valor,
  aoMudar,
}: {
  modelo: ModeloDePeca;
  valor: Aderencia;
  aoMudar: (aderencia: Aderencia) => void;
}) {
  const opcoes = aceitaMolde(modelo)
    ? ADERENCIAS
    : ADERENCIAS.filter((a) => a.valor !== "molde");
  return (
    <div className="space-y-1">
      <Grupo
        nome="aderencia"
        legenda="Aderência"
        opcoes={opcoes}
        atual={valor}
        aoMudar={aoMudar}
      />
      {!aceitaMolde(modelo) && (
        <p className="text-xs text-muted-foreground">
          O Molde precisa do modelo em .docx; este está em PDF.
        </p>
      )}
    </div>
  );
}
