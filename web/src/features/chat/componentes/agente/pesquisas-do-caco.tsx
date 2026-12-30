import { Carregando, EstadoErro, EstadoVazio, Esqueleto } from "@/ui/estado";

import { usePesquisasDoCaco, type CacoPesquisa } from "../../api/caco";
import { prazoLegivel } from "../../formatacao";
import { LinkDoCaco } from "./link-do-caco";

const ORIGEM: Record<CacoPesquisa["origem"], string> = {
  chat: "Chat",
  producao: "Produção Jurídica",
  minutonm: "MinutoNM",
  tribunal: "Jurisprudência",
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

const MOTIVO: Record<NonNullable<CacoPesquisa["motivo"]>, string> = {
  dado_do_escritorio: "O assunto trazia, ou podia trazer, dado do escritório ou de cliente",
  sem_assunto: "Sem os dados pessoais, não sobrou assunto para pesquisar",
  limite: "O limite de pesquisas do escritório foi atingido",
  falha: "Deu erro antes de a pesquisa sair",
};

// o gasto é gravado em dólar; três casas porque uma pesquisa custa fração de centavo
const DOLAR = new Intl.NumberFormat("pt-BR", { style: "currency", currency: "USD", maximumFractionDigits: 3 });
const SEGUNDOS = new Intl.NumberFormat("pt-BR", { maximumFractionDigits: 1 });

function detalhes(p: CacoPesquisa) {
  const partes = [p.quem, ORIGEM[p.origem], prazoLegivel(p.criadaEm, true), RESULTADO[p.resultado]];
  if (p.resultado === "recusada" || p.resultado === "iniciada") return partes.join(" · ");
  // passou do tempo: o provedor não devolveu o gasto, e o zero gravado não é o custo
  const custo = p.resultado === "demorou" ? "custo não informado" : DOLAR.format(p.custoCentavos / 100);
  return [...partes, `${SEGUNDOS.format(p.durMs / 1000)} s`, custo].join(" · ");
}

// no chat, o tema que saiu; nos documentos, o que o provedor disse ter buscado, que nem sempre vem
function assunto(p: CacoPesquisa) {
  if (p.resultado === "recusada") return p.motivo === undefined ? "Motivo não registrado" : MOTIVO[p.motivo];
  if (p.origem === "chat") return p.tema ?? "Tema não registrado";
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

// spec 115, itens 11 e 12b: a direção confere o que saiu para a internet, de onde, e o que não saiu e por quê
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
  if (q.data.length === 0) return <EstadoVazio titulo="O Caco ainda não pesquisou na internet." />;
  return (
    <ul className="divide-y">
      {q.data.map((p) => (
        <Pesquisa key={p.id} p={p} />
      ))}
    </ul>
  );
}
