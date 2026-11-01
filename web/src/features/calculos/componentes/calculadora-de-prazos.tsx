import { cn } from "cn";

import { Button } from "@/ui/button";

import { mascaraDeData, NOME_DA_FORMA, NOME_DO_BENEFICIO, PRAZOS_FREQUENTES } from "../formatacao";
import { Cabecalho, Campo, Interruptor, Recuado, Seletor } from "./campos";
import { ResultadoDoPrazo } from "./resultado-do-prazo";
import {
  useFormularioDoPrazo,
  type ChavesDoPrazo,
  type FormularioDoPrazo,
} from "./use-formulario-do-prazo";

/*
 * Contagem de prazo processual. A conta é do servidor (spec 035, B1-B11); a tela mostra o
 * passo a passo com o artigo ao lado, porque quem assina a petição precisa conferir.
 */
export function CalculadoraDePrazos() {
  const f = useFormularioDoPrazo();
  return (
    <div className="space-y-4">
      <div className="space-y-4 rounded-lg border bg-card p-4">
        <Cabecalho
          titulo="Contagem de prazo"
          subtitulo="Dias úteis, feriados e suspensões pelo CPC"
        />
        <DataEDias f={f} />
        <Seletor
          rotulo="Quem tem o prazo"
          valor={f.valores.beneficio}
          opcoes={NOME_DO_BENEFICIO}
          aoMudar={f.mudar.setBeneficio}
        />
        <Chaves f={f} />
        {f.erroGeral !== undefined && (
          <p role="alert" className="text-xs text-destructive">
            {f.erroGeral}
          </p>
        )}
        <Button onClick={f.calcular} disabled={f.calculo.isPending} className="w-full">
          {f.calculo.isPending ? "Calculando..." : "Calcular prazo"}
        </Button>
      </div>
      {f.calculo.data !== undefined && <ResultadoDoPrazo resultado={f.calculo.data} />}
    </div>
  );
}

function DataEDias({ f }: { f: FormularioDoPrazo }) {
  const { data, dias } = f.valores;
  return (
    <>
      <FormaDeComunicacao f={f} />
      <div className="grid gap-3 sm:grid-cols-2">
        <Campo
          rotulo="Data"
          name="data"
          placeholder="dd/mm/aaaa"
          inputMode="numeric"
          value={data}
          onChange={(e) => f.mudar.setData(mascaraDeData(e.target.value))}
          erro={f.erroDo("data")}
        />
        <Campo
          rotulo="Prazo em dias"
          name="dias"
          inputMode="numeric"
          value={dias}
          onChange={(e) => f.mudar.setDias(e.target.value.replace(/\D/g, ""))}
          erro={f.erroDo("dias")}
        />
      </div>
      <Atalhos f={f} />
    </>
  );
}

function Atalhos({ f }: { f: FormularioDoPrazo }) {
  return (
    <div className="flex flex-wrap gap-1.5">
      {PRAZOS_FREQUENTES.map((p) => (
        <button
          key={p.rotulo}
          type="button"
          title={p.fundamento}
          onClick={() => {
            f.mudar.setDias(String(p.dias));
            f.mudar.setChaves((c) => ({ ...c, emDiasUteis: true }));
          }}
          className={cn(
            "rounded-full px-2.5 py-1 text-[11px] transition-colors", // unslop-ignore: atalho em pílula, igual ao NM ONE
            Number(f.valores.dias) === p.dias
              ? "bg-canal-acento-suave text-canal-acento-texto"
              : "bg-muted text-muted-foreground hover:bg-canal-acento-suave hover:text-canal-acento-texto",
          )}
        >
          {p.rotulo} · {p.dias}
        </button>
      ))}
    </div>
  );
}

const INTERRUPTORES: { chave: keyof ChavesDoPrazo; titulo: string; detalhe: string }[] = [
  {
    chave: "emDiasUteis",
    titulo: "Contar só dias úteis",
    detalhe: "CPC art. 219. Desligue apenas para prazo de direito material, como prescrição.",
  },
  {
    chave: "processoEletronico",
    titulo: "Processo eletrônico",
    detalhe: "Afasta o prazo em dobro dos litisconsortes (CPC art. 229, §2º).",
  },
  {
    chave: "incluirForenses",
    titulo: "Feriados forenses",
    detalhe: "Dia do Advogado, Dia de Reis e outros da Lei 5.010/66.",
  },
  {
    chave: "incluirSuspensaoDeFimDeAno",
    titulo: "Suspensão de 20/12 a 20/01",
    detalhe: "CPC art. 220.",
  },
];

function Chaves({ f }: { f: FormularioDoPrazo }) {
  return (
    <Recuado className="space-y-3">
      {INTERRUPTORES.map((o) => (
        <Interruptor
          key={o.chave}
          titulo={o.titulo}
          detalhe={o.detalhe}
          ligado={f.valores.chaves[o.chave]}
          aoMudar={(v) => f.mudar.setChaves((c) => ({ ...c, [o.chave]: v }))}
        />
      ))}
    </Recuado>
  );
}

function FormaDeComunicacao({ f }: { f: FormularioDoPrazo }) {
  const { forma } = f.valores;
  return (
    <div>
      <Seletor
        rotulo="Como a parte foi comunicada"
        valor={forma}
        opcoes={NOME_DA_FORMA}
        aoMudar={f.mudar.setForma}
      />
      {forma === "djen_disponibilizacao" && (
        <p className="mt-1.5 text-[11px] text-muted-foreground">
          A publicação é o primeiro dia útil seguinte, e a contagem começa no dia útil depois dela
          (CPC art. 224, §2º).
        </p>
      )}
    </div>
  );
}
