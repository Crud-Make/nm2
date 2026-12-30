import { Carregando, EstadoErro, EstadoVazio, Esqueleto } from "@/ui/estado";

import { usePesquisasDoCaco, type CacoPesquisa } from "../../api/caco";
import { prazoLegivel } from "../../formatacao";
import { LinkDoCaco } from "./link-do-caco";

const ORIGEM: Record<CacoPesquisa["origem"], string> = {
  chat: "Chat",
  producao: "Produção Jurídica",
  minutonm: "MinutoNM",
  tribunal: "Tribunal ou leis",
};

const RESULTADO: Record<CacoPesquisa["resultado"], string> = {
  iniciada: "Sem resultado gravado",
  ok: "Achou resposta",
  sem_fonte: "Não achou fonte",
  falhou: "Não deu certo",
  demorou: "Passou do tempo",
  desligada: "Pesquisa desligada na conta",
  recusada: "Não saiu para a internet",
};

// a consulta a tribunal ou a leis vem na mesma lista: as palavras servem a julgado e a lei (spec 116, item 14)
const RESULTADO_DA_CONSULTA: Record<CacoPesquisa["resultado"], string> = {
  ...RESULTADO,
  iniciada: "A resposta saiu antes de a consulta acabar",
  ok: "Trouxe resultado",
  sem_fonte: "Não achou nada",
  recusada: "Não foi enviada",
};

const MOTIVO: Record<NonNullable<CacoPesquisa["motivo"]>, string> = {
  dado_do_escritorio: "O assunto trazia, ou podia trazer, dado do escritório ou de cliente",
  sem_assunto: "Não deu para tirar do texto um assunto público para pesquisar",
  limite: "O limite de pesquisas do escritório foi atingido",
  falha: "Deu erro antes de a pesquisa sair",
};

// o gasto é gravado em dólar; três casas porque uma pesquisa custa fração de centavo
const DOLAR = new Intl.NumberFormat("pt-BR", { style: "currency", currency: "USD", maximumFractionDigits: 3 });
// três algarismos, e não uma casa: a consulta a leis leva milésimos e viraria "0 s"
const SEGUNDOS = new Intl.NumberFormat("pt-BR", { maximumSignificantDigits: 3 });

function detalhes(p: CacoPesquisa) {
  const consulta = p.origem === "tribunal";
  const resultado = (consulta ? RESULTADO_DA_CONSULTA : RESULTADO)[p.resultado];
  const onde = p.onde === undefined ? ORIGEM[p.origem] : `Busca em ${p.onde}`;
  const partes = [p.quem, onde, prazoLegivel(p.criadaEm, true), resultado];
  const tempo = `${SEGUNDOS.format(p.durMs / 1000)} s`;
  // de graça, não mostra custo; a de antes da spec 116 não tem o tempo
  if (consulta) return (p.durMs > 0 ? [...partes, tempo] : partes).join(" · ");
  if (p.resultado === "recusada" || p.resultado === "iniciada") return partes.join(" · ");
  // passou do tempo: o provedor não devolveu o gasto, e o zero gravado não é o custo
  const custo = p.resultado === "demorou" ? "custo não informado" : DOLAR.format(p.custoCentavos / 100);
  return [...partes, tempo, custo].join(" · ");
}

// no chat e na consulta a tribunal ou a leis, o tema que saiu; nos documentos, o que o provedor disse ter buscado, se disse
function assunto(p: CacoPesquisa) {
  if (p.resultado === "recusada") return p.motivo === undefined ? "Motivo não registrado" : MOTIVO[p.motivo];
  if (p.origem === "chat" || p.origem === "tribunal") return p.tema ?? "Tema não registrado";
  return p.termos === undefined || p.termos.length === 0 ? "Termos não informados" : p.termos.join("; ");
}

function Fontes({ fontes }: { fontes: string[] }) {
  if (fontes.length === 0) return null;
  return (
    <details className="text-xs text-muted-foreground">
      <summary className="w-fit cursor-pointer py-1 tabular-nums">Fontes ({fontes.length})</summary>
      <ul className="list-disc space-y-1 pl-5 break-all">
        {fontes.map((f, i) => (
          <li key={i}>
            {/^https?:\/\//i.test(f) ? (
              <LinkDoCaco href={f} className="underline">
                {f}
              </LinkDoCaco>
            ) : (
              f
            )}
          </li>
        ))}
      </ul>
    </details>
  );
}

function Pesquisa({ p }: { p: CacoPesquisa }) {
  return (
    <li className="py-2 text-sm">
      <p className="break-words">{assunto(p)}</p>
      <p className="text-xs text-muted-foreground tabular-nums">{detalhes(p)}</p>
      <Fontes fontes={p.fontes} />
    </li>
  );
}

// specs 115 (itens 11 e 12b) e 116 (item 14): a direção confere o que saiu, para onde, e o que não saiu e por quê
export function OQuePesquisou() {
  const q = usePesquisasDoCaco();
  if (q.isPending)
    return (
      <Carregando rotulo="Carregando pesquisas">
        <Esqueleto className="h-24 w-full" />
      </Carregando>
    );
  if (q.isError)
    return <EstadoErro mensagem="Não foi possível ler as pesquisas." aoTentar={() => void q.refetch()} />;
  if (q.data.length === 0) return <EstadoVazio titulo="O Caco ainda não pesquisou na internet, em tribunais nem em leis." />;
  return (
    <ul className="divide-y">
      {q.data.map((p) => (
        <Pesquisa key={p.id} p={p} />
      ))}
    </ul>
  );
}
