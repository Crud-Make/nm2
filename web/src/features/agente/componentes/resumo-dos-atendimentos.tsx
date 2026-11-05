import { Carregando, EstadoErro, Esqueleto } from "@/ui/estado";

import { useResumoDosAtendimentos, type ResumoAtendimentos } from "../api/atendimentos";
import { formatarNumero, formatarPercentual, formatarSegundos } from "../formatacao";
import {
  FILTROS_DE_RESULTADO,
  formatarParte,
  nomeDaFerramenta,
  nomeDoVeto,
  RESULTADOS,
} from "../textos-dos-atendimentos";

// os números dos últimos 30 dias (spec 024, cenários 1 e 13); sem dinheiro nem tokens
// agente: id do agente criado aberto; ausente = o escritório inteiro (spec 029)
export function ResumoDosAtendimentos({ agente }: { agente?: string }) {
  const consulta = useResumoDosAtendimentos(agente);
  if (consulta.isPending)
    return (
      <Carregando rotulo="Lendo o resumo dos atendimentos">
        <Esqueleto className="h-24 w-full" />
      </Carregando>
    );
  if (consulta.isError)
    return (
      <EstadoErro
        mensagem="Não foi possível ler o resumo dos atendimentos."
        aoTentar={() => void consulta.refetch()}
      />
    );
  const resumo = consulta.data;
  return (
    <section aria-labelledby="titulo-do-resumo" className="space-y-4">
      <h2 id="titulo-do-resumo" className="text-sm font-medium">
        Últimos {formatarNumero(resumo.dias)} dias
      </h2>
      {resumo.total === 0 ? (
        <p className="text-sm text-muted-foreground">
          O agente ainda não atendeu ninguém nos últimos {formatarNumero(resumo.dias)} dias.
        </p>
      ) : (
        <Numeros resumo={resumo} />
      )}
    </section>
  );
}

function Numeros({ resumo }: { resumo: ResumoAtendimentos }) {
  return (
    <div className="space-y-5">
      <dl className="grid grid-cols-2 gap-x-6 gap-y-3 sm:grid-cols-5">
        <Numero rotulo="Atendimentos" valor={formatarNumero(resumo.total)} />
        {FILTROS_DE_RESULTADO.map((resultado) => (
          <Numero
            key={resultado}
            rotulo={RESULTADOS[resultado]}
            valor={formatarNumero(resumo.porResultado[resultado])}
            parte={formatarParte(resumo.porResultado[resultado], resumo.total)}
          />
        ))}
        <Qualidade resumo={resumo} />
      </dl>
      <div className="grid gap-5 sm:grid-cols-2">
        <Ranking
          titulo="Barrado com mais frequência"
          vazio="Nenhuma mensagem foi barrada."
          linhas={resumo.vetos.map((v) => ({
            chave: v.codigo,
            nome: nomeDoVeto(v.codigo),
            valor: `${formatarNumero(v.vezes)}×`,
          }))}
        />
        <Ranking
          titulo="Ferramentas mais usadas"
          vazio="Nenhuma ferramenta foi usada."
          linhas={resumo.ferramentas.map((f) => ({
            chave: f.nome,
            nome: nomeDaFerramenta(f.nome),
            valor: `${formatarNumero(f.vezes)}×`,
            falhas: f.falhas,
          }))}
        />
      </div>
    </div>
  );
}

// sem base no período o campo vem ausente e a tela diz "sem dado" (spec 052, cenários 1, 2 e 4)
function Qualidade({ resumo }: { resumo: ResumoAtendimentos }) {
  const mediana = resumo.primeiraRespostaMedianaSegundos;
  return (
    <>
      <Numero
        rotulo="Tempo até a 1ª resposta"
        valor={formatarSegundos(resumo.primeiraRespostaMedioSegundos)}
        parte={mediana === undefined ? undefined : `mediana ${formatarSegundos(mediana)}`}
      />
      <Numero
        rotulo="Acerto da base de conhecimento"
        valor={formatarPercentual(resumo.conhecimentoPctBom)}
      />
    </>
  );
}

function Numero({ rotulo, valor, parte }: { rotulo: string; valor: string; parte?: string }) {
  return (
    <div className="space-y-0.5">
      <dt className="text-xs text-muted-foreground">{rotulo}</dt>
      <dd className="text-[15px] font-semibold tabular-nums">
        {valor}
        {parte !== undefined && (
          <span className="ml-1.5 text-xs font-normal text-muted-foreground">{parte}</span>
        )}
      </dd>
    </div>
  );
}

interface Linha {
  chave: string;
  nome: string;
  valor: string;
  falhas?: number;
}

function Ranking({ titulo, vazio, linhas }: { titulo: string; vazio: string; linhas: Linha[] }) {
  return (
    <div className="space-y-1.5">
      <h3 className="text-xs text-muted-foreground">{titulo}</h3>
      {linhas.length === 0 ? (
        <p className="text-sm text-muted-foreground">{vazio}</p>
      ) : (
        <ul className="divide-y text-sm">
          {linhas.map((linha) => (
            <li key={linha.chave} className="flex items-baseline justify-between gap-3 py-1.5">
              <span>{linha.nome}</span>
              <span className="shrink-0 text-right tabular-nums">
                {linha.valor}
                {linha.falhas !== undefined && linha.falhas > 0 && (
                  <span className="ml-2 text-destructive">
                    {formatarNumero(linha.falhas)} {linha.falhas === 1 ? "falha" : "falhas"}
                  </span>
                )}
              </span>
            </li>
          ))}
        </ul>
      )}
    </div>
  );
}
