import { Button } from "@/ui/button";

import {
  MAXIMO_DE_ARTIGOS,
  mesmoArtigo,
  useBuscarArtigos,
  type ArtigoEscolhido,
  type ArtigoLegislacao,
} from "../api/legislacao";

interface Props {
  busca: string;
  norma: string;
  escolhidos: ArtigoEscolhido[];
  aoMudar: (artigos: ArtigoEscolhido[]) => void;
}

// o texto do artigo aparece inteiro para o advogado conferir antes de pôr no contexto
export function ArtigosAchados({ busca, norma, escolhidos, aoMudar }: Props) {
  const achados = useBuscarArtigos(busca, norma);
  if (busca.trim().length < 2) return null;
  if (achados.isPending)
    return <p className="text-sm text-muted-foreground">Buscando…</p>;
  if (achados.isError) {
    return (
      <p role="alert" className="text-sm text-destructive">
        Não foi possível buscar na legislação. Tente de novo em instantes.
      </p>
    );
  }
  if (achados.data.length === 0) {
    return (
      <p className="text-sm text-muted-foreground">
        Nenhum artigo com essas palavras.
      </p>
    );
  }
  const cheio = escolhidos.length >= MAXIMO_DE_ARTIGOS;
  return (
    <>
      {cheio && (
        <p className="text-sm text-muted-foreground">
          O contexto já tem {MAXIMO_DE_ARTIGOS} artigos. Tire um para pôr outro.
        </p>
      )}
      <ul
        aria-label="Artigos achados"
        className="max-h-96 divide-y overflow-y-auto border-y"
      >
        {achados.data.map((a) => (
          <Achado
            key={`${a.norma} ${a.numero}`}
            artigo={a}
            noContexto={escolhidos.some((e) => mesmoArtigo(e, a))}
            cheio={cheio}
            aoPor={() =>
              aoMudar([...escolhidos, { norma: a.norma, numero: a.numero }])
            }
          />
        ))}
      </ul>
    </>
  );
}

interface PropsDoAchado {
  artigo: ArtigoLegislacao;
  noContexto: boolean;
  cheio: boolean;
  aoPor: () => void;
}

function Achado({ artigo, noContexto, cheio, aoPor }: PropsDoAchado) {
  const nome = `${artigo.norma} ${artigo.numero}`;
  return (
    <li className="space-y-1 py-2 text-sm">
      <div className="flex items-center justify-between gap-2">
        <span className="font-medium">{nome}</span>
        <Button
          variante="contorno"
          className="h-8"
          aria-label={
            noContexto
              ? `${nome} já está no contexto`
              : `Pôr ${nome} no contexto`
          }
          disabled={noContexto || cheio}
          onClick={aoPor}
        >
          {noContexto ? "No contexto" : "Pôr no contexto"}
        </Button>
      </div>
      <p className="whitespace-pre-line text-texto-2">{artigo.texto}</p>
    </li>
  );
}
