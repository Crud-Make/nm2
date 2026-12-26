
import type { PastaDaCarteira } from "../api/clientes";
import { Icone } from "./icones";

const FUSO = "America/Sao_Paulo";
const DIA = new Intl.DateTimeFormat("en-CA", { timeZone: FUSO });
const HORA = new Intl.DateTimeFormat("pt-BR", {
  timeZone: FUSO,
  hour: "2-digit",
  minute: "2-digit",
});
const DATA = new Intl.DateTimeFormat("pt-BR", {
  timeZone: FUSO,
  dateStyle: "short",
});

// "Hoje, 14:32", "Ontem, 09:10" ou dd/mm/aaaa, no fuso do escritório (NM ONE ControladoriaPage.tsx:46-54)
export function dataRelativa(iso: string, agora: Date = new Date()): string {
  const data = new Date(iso);
  const ontem = new Date(agora.getTime() - 24 * 60 * 60 * 1000);
  const dia = DIA.format(data);
  if (dia === DIA.format(agora)) return `Hoje, ${HORA.format(data)}`;
  if (dia === DIA.format(ontem)) return `Ontem, ${HORA.format(data)}`;
  return DATA.format(data);
}

export function pendentes(pasta: PastaDaCarteira) {
  return Math.max(0, pasta.barema.total - pasta.barema.recebidos);
}

// documentação como número: "pendentes/total", "ok" ou "sem barema"; pasta sem checklist nunca parece
// completa (NM ONE ControladoriaPage.tsx:75-111)
export function ChipDocumentos({ pasta }: { pasta: PastaDaCarteira }) {
  const { total } = pasta.barema;
  const faltam = pendentes(pasta);
  if (total === 0) {
    return (
      <span
        title="Nenhum barema atribuído a esta pasta"
        className="shrink-0 rounded border border-dashed px-1.5 text-[11px] leading-[16px] text-muted-foreground"
      >
        sem barema
      </span>
    );
  }
  if (faltam === 0) {
    return (
      <span
        title="Documentação completa"
        className="shrink-0 rounded bg-emerald-600/10 px-1.5 text-[11px] leading-[18px] font-semibold text-emerald-700 dark:text-emerald-400"
      >
        ok
      </span>
    );
  }
  return (
    <span
      title={`${faltam} de ${total} documentos faltando`}
      className="shrink-0 rounded bg-destructive/10 px-1.5 text-[11px] leading-[18px] font-semibold text-destructive tabular-nums"
    >
      {faltam}/{total}
    </span>
  );
}

// avisos que não podem esperar a leitura do nome (ControladoriaPage.tsx:473-490)
export function SinaisDaPasta({ pasta }: { pasta: PastaDaCarteira }) {
  const sinal = "flex";
  // coluna fixa, vazia ou não, para as etiquetas começarem alinhadas (spec 098)
  return (
    <span className="flex w-9 shrink-0 items-center gap-1">
      {pasta.audienciaMarcada === true && (
        <span title="Audiência marcada" className={sinal}>
          <Icone nome="agendaRelogio" classe="size-3.5 text-primary" />
          <span className="sr-only">Audiência marcada</span>
        </span>
      )}
      {pasta.prazoFatal === true && (
        <span title="Prazo fatal em aberto" className={sinal}>
          <Icone nome="alarme" classe="size-3.5 text-destructive" />
          <span className="sr-only">Prazo fatal em aberto</span>
        </span>
      )}
    </span>
  );
}

export function QuandoMudou({ pasta }: { pasta: PastaDaCarteira }) {
  if (pasta.atualizadoEm === undefined) return null;
  return (
    <time
      dateTime={pasta.atualizadoEm}
      title="Última alteração"
      className="block w-24 shrink-0 text-right text-xs text-muted-foreground tabular-nums"
    >
      {dataRelativa(pasta.atualizadoEm)}
    </time>
  );
}
