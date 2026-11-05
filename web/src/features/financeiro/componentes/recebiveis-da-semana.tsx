import { type ReactNode, useState } from "react";

import { Button } from "@/ui/button";
import { Carregando, EstadoErro, Esqueleto } from "@/ui/estado";

import { type Recebivel, useBaixarRecebiveisPdf, useRecebiveisDaSemana } from "../api/recebiveis";
import { dataBr, diaEMes, dinheiro } from "../formatacao";
import { diaDaSemana, hoje, segundaDaSemana, somarDias } from "../semana";
import { TabelaDaSemana, totaisDaSemana } from "./tabela-da-semana";

function salvar(arquivo: Blob, segunda: string) {
  const url = URL.createObjectURL(arquivo);
  const link = document.createElement("a");
  link.href = url;
  link.download = `recebiveis-${segunda}.pdf`;
  link.click();
  // o navegador precisa do endereço até começar a baixar
  setTimeout(() => URL.revokeObjectURL(url), 1000);
}

function Totais({ itens }: { itens: Recebivel[] }) {
  const t = totaisDaSemana(itens);
  const blocos = [
    { rotulo: "Previsto", valor: t.previsto },
    { rotulo: "Recebido", valor: t.recebido },
    { rotulo: "Em aberto", valor: t.emAberto },
  ];
  return (
    <dl className="grid grid-cols-3 gap-2">
      {blocos.map((b) => (
        <div key={b.rotulo} className="rounded-md border px-3 py-2">
          <dt className="text-xs text-muted-foreground">{b.rotulo}</dt>
          <dd className="truncate text-base font-semibold tabular-nums">{dinheiro(b.valor)}</dd>
        </div>
      ))}
    </dl>
  );
}

function Conteudo({ segunda, domingo }: { segunda: string; domingo: string }) {
  const consulta = useRecebiveisDaSemana(segunda, domingo);
  if (consulta.isPending) {
    return (
      <Carregando rotulo="Carregando os recebíveis da semana">
        <Esqueleto className="h-14 w-full" />
        <Esqueleto className="mt-3 h-24 w-full" />
      </Carregando>
    );
  }
  if (consulta.isError) {
    return (
      <EstadoErro
        mensagem="Não deu para carregar os recebíveis da semana. Confira a conexão e tente de novo."
        aoTentar={() => void consulta.refetch()}
      />
    );
  }
  const { itens, total } = consulta.data;
  if (itens.length === 0) {
    return (
      <p className="text-sm text-muted-foreground">
        Nenhuma parcela vence nesta semana. Use as setas para ver outras semanas.
      </p>
    );
  }
  return (
    <div className="flex flex-col gap-3">
      <Totais itens={itens} />
      <TabelaDaSemana itens={itens} />
      {total > itens.length ? (
        <p className="text-xs text-muted-foreground">
          Mostrando {itens.length} de {total}; o PDF traz todas.
        </p>
      ) : null}
    </div>
  );
}

function Navegacao({
  aoVoltar,
  aoAvancar,
  children,
}: {
  aoVoltar: () => void;
  aoAvancar: () => void;
  children: ReactNode;
}) {
  return (
    <div className="flex items-center gap-1">
      <Button
        variante="contorno"
        className="h-8 w-8 px-0"
        aria-label="Semana anterior"
        onClick={aoVoltar}
      >
        ‹
      </Button>
      <Button
        variante="contorno"
        className="h-8 w-8 px-0"
        aria-label="Próxima semana"
        onClick={aoAvancar}
      >
        ›
      </Button>
      {children}
    </div>
  );
}

export function RecebiveisDaSemana() {
  const atual = segundaDaSemana(hoje());
  const [segunda, setSegunda] = useState(atual);
  const domingo = somarDias(segunda, 6);
  const pdf = useBaixarRecebiveisPdf();

  return (
    <section aria-label="Recebíveis da semana" className="flex flex-col gap-3">
      <header className="flex flex-wrap items-center justify-between gap-2">
        <div>
          <h3 className="text-sm font-medium">Recebíveis da semana</h3>
          <p className="text-xs text-muted-foreground tabular-nums">
            {segunda === atual ? "Esta semana · " : ""}
            {diaDaSemana(segunda)} {diaEMes(segunda)} a {diaDaSemana(domingo)} {dataBr(domingo)}
          </p>
        </div>
        <Navegacao
          aoVoltar={() => setSegunda(somarDias(segunda, -7))}
          aoAvancar={() => setSegunda(somarDias(segunda, 7))}
        >
          <Button
            variante="contorno"
            className="h-8"
            disabled={pdf.isPending}
            onClick={() =>
              pdf.mutate({ segunda, domingo }, { onSuccess: (a) => salvar(a, segunda) })
            }
          >
            {pdf.isPending ? "Gerando PDF" : "Baixar PDF"}
          </Button>
        </Navegacao>
      </header>
      {pdf.isError ? (
        <p role="alert" className="text-xs text-destructive">
          Não deu para gerar o PDF. Tente de novo em instantes.
        </p>
      ) : null}
      <Conteudo segunda={segunda} domingo={domingo} />
    </section>
  );
}
