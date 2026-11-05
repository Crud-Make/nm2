import { cn } from "cn";

import { Button } from "@/ui/button";

import { mascaraDeData, textoDoFaltando } from "../formatacao";
import { Cabecalho, Campo, Interruptor, Recuado } from "./campos";
import { IndicesUsados } from "./indices-usados";
import { LerDocumentoDoInss } from "./ler-documento-inss";
import { ResultadoDosAtrasados } from "./resultado-dos-atrasados";
import {
  useFormularioDosAtrasados,
  type FormularioDosAtrasados,
  type Momento,
  type NomeDoCampo,
} from "./use-formulario-dos-atrasados";

/*
 * Planilha de atrasados do INSS, a que vai junto com a inicial. A conta toda é do servidor
 * (spec 035, A1-A16); a tela só pede os dados e mostra o que voltou.
 */
export function AtrasadosPrevidenciarios() {
  const f = useFormularioDosAtrasados();
  return (
    <div className="space-y-4">
      <div className="space-y-4 rounded-lg border bg-card p-4">
        <Cabecalho
          titulo="Atrasados do benefício"
          subtitulo="A planilha que vai anexada à inicial, com o enquadramento em RPV"
        />
        <IndicesUsados />
        <LerDocumentoDoInss aoConfirmar={f.preencher} />
        <EscolhaDoMomento f={f} />
        <DadosDoCalculo f={f} />
        <ErroGeral f={f} />
        <Button onClick={f.calcular} disabled={f.calculo.isPending} className="w-full">
          {f.calculo.isPending ? "Calculando..." : "Calcular atrasados"}
        </Button>
      </div>
      {f.calculo.data !== undefined && f.calculo.variables !== undefined && (
        <ResultadoDosAtrasados entrada={f.calculo.variables} resultado={f.calculo.data} />
      )}
    </div>
  );
}

function ErroGeral({ f }: { f: FormularioDosAtrasados }) {
  const erro = f.erroGeral;
  if (erro === null) return null;
  return (
    <div role="alert" className="space-y-1 text-xs text-destructive">
      {erro.faltando.length === 0 ? (
        <p>{erro.message}</p>
      ) : (
        erro.faltando.map((x) => <p key={x.indice}>{textoDoFaltando(x)}</p>)
      )}
    </div>
  );
}

const MOMENTOS: { v: Momento; t: string; d: string }[] = [
  { v: "inicial", t: "Anexar à petição inicial", d: "Ainda não há processo nem citação" },
  { v: "em_curso", t: "Processo já em andamento", d: "Já houve citação do INSS" },
];

function EscolhaDoMomento({ f }: { f: FormularioDosAtrasados }) {
  return (
    <Recuado>
      <p className="mb-2 text-xs font-medium">Para que serve esta planilha</p>
      <div className="grid gap-2 sm:grid-cols-2">
        {MOMENTOS.map((o) => (
          <button
            key={o.v}
            type="button"
            aria-pressed={f.momento === o.v}
            onClick={() => f.setMomento(o.v)}
            className={cn(
              "rounded-lg border p-3 text-left transition-colors",
              f.momento === o.v
                ? "border-canal-acento bg-canal-acento-suave"
                : "border-border hover:bg-pairar",
            )}
          >
            <p className="text-sm font-medium">{o.t}</p>
            <p className="mt-0.5 text-[11px] text-muted-foreground">{o.d}</p>
          </button>
        ))}
      </div>
      {f.momento === "inicial" && (
        <p className="mt-2 text-[11px] text-muted-foreground">
          Sem processo não há citação, e sem citação não há juros de mora (Súmula 204 do STJ). A
          planilha leva as parcelas e a correção.
        </p>
      )}
    </Recuado>
  );
}

function DadosDoCalculo({ f }: { f: FormularioDosAtrasados }) {
  const campo = (nome: NomeDoCampo, rotulo: string, extra: Extra = {}) => (
    <CampoDoCalculo f={f} nome={nome} rotulo={rotulo} {...extra} />
  );
  const inicial = f.momento === "inicial";
  return (
    <Recuado className="space-y-3">
      <p className="text-xs font-medium">Dados do cálculo</p>
      <div className="grid gap-3 sm:grid-cols-2">
        {campo("dib", "Início do benefício (DIB)", { data: true })}
        {campo("rmiCentavos", "Renda mensal inicial (RMI)")}
        {campo(
          "dataAjuizamento",
          inicial ? "Data prevista para protocolar" : "Data do ajuizamento",
          {
            data: true,
            dica: "Corta as parcelas de mais de 5 anos",
          },
        )}
        {!inicial &&
          campo("dataCitacao", "Data da citação", {
            data: true,
            dica: "Os juros correm daqui (Súmula 204 STJ)",
          })}
        {campo("dataFinal", "Atualizar até", { data: true })}
        {campo("jaRecebidoCentavos", "Já recebido (a abater)")}
        {campo("salarioMinimoCentavos", "Salário mínimo de referência", {
          dica: "Define o teto da RPV (60 salários). Em branco: o último mínimo importado",
        })}
      </div>
      <ChavesDosAtrasados f={f} />
    </Recuado>
  );
}

function ChavesDosAtrasados({ f }: { f: FormularioDosAtrasados }) {
  return (
    <>
      <Interruptor
        titulo="Incluir 13º (abono anual)"
        detalhe="Lei 8.213/91, art. 40"
        ligado={f.chaves.incluirDecimoTerceiro}
        aoMudar={(v) => f.setChaves((c) => ({ ...c, incluirDecimoTerceiro: v }))}
      />
      <Interruptor
        titulo="Benefício no salário mínimo"
        detalhe="Segue o reajuste do mínimo em vez do INPC"
        ligado={f.chaves.noSalarioMinimo}
        aoMudar={(v) => f.setChaves((c) => ({ ...c, noSalarioMinimo: v }))}
      />
    </>
  );
}

interface Extra {
  dica?: string;
  data?: boolean;
}

function CampoDoCalculo(
  props: Extra & { f: FormularioDosAtrasados; nome: NomeDoCampo; rotulo: string },
) {
  const { f, nome, data = false } = props;
  return (
    <Campo
      rotulo={props.rotulo}
      name={nome}
      dica={props.dica}
      value={f.textos[nome]}
      placeholder={data ? "dd/mm/aaaa" : "0,00"}
      inputMode={data ? "numeric" : "decimal"}
      onChange={(e) => f.mudarTexto(nome, data ? mascaraDeData(e.target.value) : e.target.value)}
      erro={f.erroDo(nome)}
    />
  );
}
