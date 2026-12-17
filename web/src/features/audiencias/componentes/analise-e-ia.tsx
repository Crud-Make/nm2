import type { TipoAudiencia } from "../rotulos";
import { CartaoFaseDois } from "./fase-dois";
import { PreparoIa } from "./preparo-ia";

// spec 033, cenário 28: só os cartões "Fase 2" do NM ONE (AnaliseIaTab.tsx), sem chamada nenhuma
const COM_TESTEMUNHAS: TipoAudiencia[] = ["instrucao_julgamento", "una", "justificacao"];

const CARTOES = [
  {
    titulo: "Análise Inteligente da Audiência",
    texto:
      "O Caco vai ler as peças do processo (inicial, contestação, réplica, decisões, laudos) e montar um resumo focado na preparação desta audiência.",
  },
  {
    titulo: "Roteiro da Audiência",
    texto:
      "Resumo do caso, pontos controvertidos, provas, pontos de atenção e estratégia sugerida — sempre como apoio, para revisão do advogado antes da audiência.",
  },
  {
    titulo: "Perguntas Sugeridas pelo Caco",
    texto:
      "Perguntas separadas por destinatário (cliente, testemunhas próprias, testemunhas da parte contrária) — editáveis e organizáveis antes da audiência.",
  },
  {
    titulo: "Alertas Importantes",
    texto:
      "Pontos que merecem atenção especial, identificados na leitura do processo — por exemplo, alegações da contestação ainda sem resposta.",
  },
];

const REUNIAO = {
  titulo: "Relatório de Reunião com Testemunha",
  texto:
    "Quando a orientação acontecer por um canal integrado, o Caco pode gerar um relatório automático (assuntos tratados, pontos relevantes, pendências) e salvar direto na ficha da testemunha.",
};

export function AnaliseEIa({ id, tipo }: { id: string; tipo: TipoAudiencia }) {
  const cartoes = COM_TESTEMUNHAS.includes(tipo) ? [...CARTOES, REUNIAO] : CARTOES;
  return (
    <div className="space-y-4">
      <PreparoIa audienciaId={id} />
      <p className="rounded-md border px-3 py-2.5 text-xs text-muted-foreground">
        Esta aba é um apoio à preparação, não um substituto do advogado. O preparo do Caco acima já
        funciona; os cartões abaixo ainda não foram construídos. Tudo é para revisão e validação
        antes de usar em audiência.
      </p>
      <div className="grid gap-4 sm:grid-cols-2">
        {cartoes.map((c) => (
          <CartaoFaseDois key={c.titulo} titulo={c.titulo} texto={c.texto} />
        ))}
      </div>
    </div>
  );
}
