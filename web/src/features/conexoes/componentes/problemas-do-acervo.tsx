import type { ProblemaFragmento } from "../api/validacao-acervo";

export const n = (v: number) => v.toLocaleString("pt-BR");

export const plural = (q: number, um: string, varios: string) => `${n(q)} ${q === 1 ? um : varios}`;

const ROTULO: Record<ProblemaFragmento["tipo"], string> = {
  cabecalho: "ID do cabeçalho diferente do gravado",
  texto_ausente: "Texto que não está no arquivo original",
  id_de_outra_tarefa: "Trecho com ID de outra tarefa",
  tarefa_sem_fragmento: "Tarefa do arquivo sem trecho",
  original_indisponivel: "Arquivo original não abriu",
  aguardando_refragmentar: "Aguardando novo corte",
  titulo_diferente: "Título diferente da tarefa importada do ClickUp",
  duplicado: "Conteúdo repetido em outra fonte",
};

function ehTipo(tipo: string): tipo is ProblemaFragmento["tipo"] {
  return Object.hasOwn(ROTULO, tipo);
}

// a contagem por tipo vem como mapa de texto; tipo fora do contrato aparece com o nome cru
export function rotuloDoProblema(tipo: string): string {
  return ehTipo(tipo) ? ROTULO[tipo] : tipo;
}

// o novo corte é aviso, não erro: a fonte foi fragmentada pela regra antiga e espera a refragmentação
export const ehAviso = (tipo: string) => tipo === "aguardando_refragmentar";

// erros primeiro, do mais frequente; o aviso por último
export function contagens(problemas: Record<string, number>): [string, number][] {
  return Object.entries(problemas)
    .filter(([, q]) => q > 0)
    .sort(([a, qa], [b, qb]) => Number(ehAviso(a)) - Number(ehAviso(b)) || qb - qa);
}

export function Numero(p: { rotulo: string; valor: number; destaque?: boolean }) {
  return (
    <div>
      <dt className="text-muted-foreground">{p.rotulo}</dt>
      <dd
        className={`text-lg font-semibold tabular-nums ${p.destaque === true ? "text-atencao" : ""}`}
      >
        {n(p.valor)}
      </dd>
    </div>
  );
}

function Rotulo({ tipo }: { tipo: string }) {
  return (
    <span>
      {rotuloDoProblema(tipo)}
      {ehAviso(tipo) && <span className="text-atencao"> · aviso</span>}
    </span>
  );
}

export function ProblemasPorTipo({ problemas }: { problemas: Record<string, number> }) {
  const linhas = contagens(problemas);
  if (linhas.length === 0) return <p>Nenhum problema nos trechos conferidos.</p>;
  return (
    <ul className="max-w-xl divide-y border-y" aria-label="Problemas por tipo">
      {linhas.map(([tipo, quantos]) => (
        <li key={tipo} className="flex items-baseline justify-between gap-4 py-1">
          <Rotulo tipo={tipo} />
          <span
            className={`font-semibold tabular-nums ${ehAviso(tipo) ? "text-atencao" : "text-destructive"}`}
          >
            {n(quantos)}
          </span>
        </li>
      ))}
    </ul>
  );
}

const COLUNAS = ["Fonte", "Parte", "Tarefa", "Problema", "IDs estranhos", "Última linha"] as const;

export function TabelaDeProblemas({
  lista,
  legenda,
}: {
  lista: ProblemaFragmento[];
  legenda: string;
}) {
  return (
    <div className="max-h-96 overflow-auto">
      <table className="w-full text-sm">
        <caption className="sr-only">{legenda}</caption>
        <thead>
          <tr className="border-b text-left text-muted-foreground">
            {COLUNAS.map((c) => (
              <th key={c} className={`py-1 pr-4 font-medium ${c === "Parte" ? "text-right" : ""}`}>
                {c}
              </th>
            ))}
          </tr>
        </thead>
        <tbody>
          {lista.map((p, i) => (
            <LinhaDoProblema key={`${p.fonte}-${p.parte}-${p.tipo}-${i}`} p={p} />
          ))}
        </tbody>
      </table>
    </div>
  );
}

function LinhaDoProblema({ p }: { p: ProblemaFragmento }) {
  return (
    <tr className="border-b align-top last:border-0">
      <td className="py-1 pr-4">
        <span className="block max-w-56 truncate" title={p.fonte}>
          {p.fonte}
        </span>
      </td>
      <td className="py-1 pr-4 text-right tabular-nums">{p.parte > 0 ? n(p.parte) : "—"}</td>
      <td className="py-1 pr-4 font-mono text-xs">{p.tarefa ?? "—"}</td>
      <td className="py-1 pr-4">
        <Rotulo tipo={p.tipo} />
        <Detalhe p={p} />
      </td>
      <td className="py-1 pr-4 font-mono text-xs">{p.idsEstranhos?.join(", ") || "—"}</td>
      <td className="py-1 text-muted-foreground">
        <span className="block max-w-72 truncate" title={p.ultimaLinha}>
          {p.ultimaLinha || "—"}
        </span>
      </td>
    </tr>
  );
}

// título esperado contra o do trecho (titulo_diferente) e as outras fontes com o mesmo conteúdo (duplicado)
function Detalhe({ p }: { p: ProblemaFragmento }) {
  const titulos = p.tituloEsperado !== undefined || p.tituloNoTrecho !== undefined;
  const outras = p.outrasFontes ?? [];
  return (
    <>
      {titulos && (
        <span className="block text-muted-foreground">
          Esperado: {p.tituloEsperado ?? "—"} · No trecho: {p.tituloNoTrecho ?? "—"}
        </span>
      )}
      {outras.length > 0 && (
        <span className="block text-muted-foreground">Também em: {outras.join(", ")}</span>
      )}
    </>
  );
}
