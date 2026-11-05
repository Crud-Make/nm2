import type { VersaoAgente } from "../api/agentes";
import { diferencaPorLinha, linhasDe, type LinhaDaDiferenca } from "../diferenca";
import { nomeDoVeto } from "../textos-dos-atendimentos";

// spec 024, cenário 8: lado a lado no desktop, uma embaixo da outra no celular
export function Comparacao({ anterior, versao }: { anterior: VersaoAgente; versao: VersaoAgente }) {
  const instrucoes = diferencaPorLinha(linhasDe(anterior.instrucoes), linhasDe(versao.instrucoes));
  const palavras = diferencaPorLinha(anterior.palavras, versao.palavras);
  const colunas = { antes: `Versão ${anterior.numero}`, depois: `Versão ${versao.numero}` };
  return (
    <section
      aria-label={`Versão ${anterior.numero} comparada com a versão ${versao.numero}`}
      className="space-y-3"
    >
      <ParDeColunas titulo="Instruções" linhas={instrucoes} {...colunas} />
      <ParDeColunas titulo="Palavras do escritório" linhas={palavras} {...colunas} />
      <VetosLadoALado anterior={anterior} versao={versao} {...colunas} />
    </section>
  );
}

// spec 052, cenário 3: contagem simples, nunca percentual (versão recente tem menos atendimentos)
function VetosLadoALado({
  anterior,
  versao,
  antes,
  depois,
}: {
  anterior: VersaoAgente;
  versao: VersaoAgente;
  antes: string;
  depois: string;
}) {
  const vezesAntes = new Map(anterior.vetosPorTipo.map((v) => [v.codigo, v.vezes]));
  const vezesDepois = new Map(versao.vetosPorTipo.map((v) => [v.codigo, v.vezes]));
  // ordem: a da versão atual (mais comum primeiro), depois o que só a anterior teve
  const codigos = [...new Set([...vezesDepois.keys(), ...vezesAntes.keys()])];
  if (codigos.length === 0) return null;
  return (
    <div className="space-y-1">
      <h4 className="text-xs font-medium text-texto-2">Vetos desta versão vs. da anterior</h4>
      <table className="w-full text-xs">
        <CabecalhoDosVetos antes={antes} depois={depois} />
        <tbody>
          {codigos.map((codigo) => (
            <tr key={codigo} className="border-b last:border-0">
              <th scope="row" className="py-1 pr-3 text-left font-normal">
                {nomeDoVeto(codigo)}
              </th>
              <td className="py-1 pr-3 text-right tabular-nums">{vezesAntes.get(codigo) ?? 0}</td>
              <td className="py-1 text-right tabular-nums">{vezesDepois.get(codigo) ?? 0}</td>
            </tr>
          ))}
        </tbody>
      </table>
    </div>
  );
}

function CabecalhoDosVetos({ antes, depois }: { antes: string; depois: string }) {
  return (
    <thead className="text-muted-foreground">
      <tr className="border-b">
        <th scope="col" className="py-1.5 pr-3 text-left font-normal">
          Veto
        </th>
        <th scope="col" className="py-1.5 pr-3 text-right font-normal">
          {antes}
        </th>
        <th scope="col" className="py-1.5 text-right font-normal">
          {depois}
        </th>
      </tr>
    </thead>
  );
}

interface PropsDoPar {
  titulo: string;
  linhas: LinhaDaDiferenca[];
  antes: string;
  depois: string;
}

function ParDeColunas({ titulo, linhas, antes, depois }: PropsDoPar) {
  if (linhas.every((l) => l.tipo === "igual")) {
    return <p className="text-xs text-muted-foreground">{titulo}: sem mudança.</p>;
  }
  return (
    <div className="space-y-1">
      <h4 className="text-xs font-medium text-texto-2">{titulo}</h4>
      <div className="grid gap-2 md:grid-cols-2">
        <Coluna
          rotulo={`${titulo}, ${antes}`}
          cabecalho={antes}
          linhas={linhas.filter((l) => l.tipo !== "acrescentada")}
        />
        <Coluna
          rotulo={`${titulo}, ${depois}`}
          cabecalho={depois}
          linhas={linhas.filter((l) => l.tipo !== "tirada")}
        />
      </div>
    </div>
  );
}

// a marca não é só cor: sinal visível e rótulo para leitor de tela
const MARCA: Record<LinhaDaDiferenca["tipo"], { sinal: string; leitura: string; classe: string }> =
  {
    igual: { sinal: "", leitura: "", classe: "text-muted-foreground" },
    tirada: { sinal: "−", leitura: "Tirada: ", classe: "bg-muted text-foreground line-through" },
    acrescentada: {
      sinal: "+",
      leitura: "Acrescentada: ",
      classe: "bg-canal-acento-suave text-foreground",
    },
  };

interface PropsDaColuna {
  rotulo: string;
  cabecalho: string;
  linhas: LinhaDaDiferenca[];
}

function Coluna({ rotulo, cabecalho, linhas }: PropsDaColuna) {
  return (
    <div className="min-w-0 rounded-lg border">
      <p className="border-b px-3 py-1.5 text-xs text-muted-foreground">{cabecalho}</p>
      <ol aria-label={rotulo} className="max-h-72 overflow-y-auto py-1 text-xs">
        {linhas.map((linha, i) => {
          const marca = MARCA[linha.tipo];
          return (
            <li key={i} className={`flex gap-2 px-3 py-0.5 ${marca.classe}`}>
              <span aria-hidden className="w-3 shrink-0 tabular-nums select-none">
                {marca.sinal}
              </span>
              <span className="min-w-0 break-words whitespace-pre-wrap">
                <span className="sr-only">{marca.leitura}</span>
                {linha.texto === "" ? " " : linha.texto}
              </span>
            </li>
          );
        })}
      </ol>
    </div>
  );
}
