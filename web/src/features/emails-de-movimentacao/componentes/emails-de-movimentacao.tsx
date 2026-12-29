import { useState } from "react";

import { Button } from "@/ui/button";
import { AvisoDeFalha, Carregando, EstadoErro, EstadoVazio, Esqueleto } from "@/ui/estado";

import { type Caixa, useCaixas, useLigarCaixa, useRemoverCaixa } from "../api/caixas";
import { ComoLigar } from "./como-ligar";
import { EditarCaixa } from "./editar-caixa";
import { NovaCaixa } from "./nova-caixa";

const quando = (iso: string) =>
  new Date(iso).toLocaleString("pt-BR", { dateStyle: "short", timeStyle: "short" });

function LinhaDeCaixa(p: { caixa: Caixa; encaminharPara: string | null }) {
  const { caixa } = p;
  const ligar = useLigarCaixa();
  const remover = useRemoverCaixa();
  const [aberto, setAberto] = useState(false);
  const [confirmando, setConfirmando] = useState(false);
  const [editando, setEditando] = useState(false);

  return (
    <li className="space-y-2 border-b px-3 py-2 last:border-b-0">
      <div className="flex items-start gap-3">
        <div className="min-w-0 flex-1">
          <div className="flex flex-wrap items-center gap-2 text-sm">
            <span className="truncate font-medium">{caixa.nome}</span>
            <span className="text-xs text-muted-foreground">
              {caixa.totalRecebidas > 0
                ? `${caixa.totalRecebidas} recebidos`
                : "nada recebido ainda"}
            </span>
            {!caixa.ativa && <span className="text-xs text-atencao">desligada</span>}
          </div>
          <p className="truncate text-xs text-muted-foreground">
            {caixa.emailOrigem} ·{" "}
            {caixa.responsavelNome ? `responsável: ${caixa.responsavelNome}` : "sem responsável"}
          </p>
          {caixa.ultimaRecebidaEm && (
            <p className="text-xs text-muted-foreground">
              último aviso em {quando(caixa.ultimaRecebidaEm)}
            </p>
          )}
        </div>
        <div className="flex shrink-0 gap-1">
          <Button
            variante="contorno"
            className="h-8 px-3 text-xs"
            aria-expanded={aberto}
            onClick={() => setAberto(!aberto)}
          >
            Como ligar
          </Button>
          <Button
            variante="fantasma"
            className="h-8 px-3 text-xs"
            aria-expanded={editando}
            onClick={() => setEditando(!editando)}
          >
            Editar
          </Button>
          <Button
            variante="fantasma"
            className="h-8 px-3 text-xs"
            disabled={ligar.isPending}
            onClick={() => ligar.mutate({ id: caixa.id, ativa: !caixa.ativa })}
          >
            {caixa.ativa ? "Desligar" : "Ligar"}
          </Button>
          <Button
            variante="fantasma"
            className="h-8 px-3 text-xs text-destructive"
            onClick={() => setConfirmando(true)}
          >
            Remover
          </Button>
        </div>
      </div>
      {(ligar.isError || remover.isError) && (
        <p role="alert" className="text-xs text-destructive">
          Não foi possível salvar. Tente de novo.
        </p>
      )}
      {confirmando && (
        <div
          role="alertdialog"
          aria-label={`Remover ${caixa.nome}`}
          className="space-y-2 rounded-lg border p-3 text-sm"
        >
          <p>
            Remover “{caixa.nome}”? Os avisos que já chegaram continuam; os novos deste e-mail
            passam a ser ignorados.
          </p>
          <div className="flex justify-end gap-2">
            <Button variante="fantasma" className="h-8" onClick={() => setConfirmando(false)}>
              Cancelar
            </Button>
            <Button
              className="h-8 bg-destructive hover:bg-destructive/90"
              disabled={remover.isPending}
              onClick={() => remover.mutate(caixa.id)}
            >
              Remover
            </Button>
          </div>
        </div>
      )}
      {editando && <EditarCaixa caixa={caixa} aoFechar={() => setEditando(false)} />}
      {aberto && <ComoLigar emailOrigem={caixa.emailOrigem} encaminharPara={p.encaminharPara} />}
    </li>
  );
}

export function EmailsDeMovimentacao() {
  const caixas = useCaixas();
  const [novo, setNovo] = useState(false);

  return (
    <section className="overflow-hidden rounded-lg border">
      <header className="flex items-center justify-between gap-2 border-b px-3 py-2">
        <div className="min-w-0">
          <h2 className="text-sm font-semibold">E-mails que recebem movimentação</h2>
          <p className="text-xs text-muted-foreground">
            Um por advogado. O aviso que o tribunal manda é encaminhado para a plataforma.
          </p>
          {caixas.data && (
            <p className="text-xs text-muted-foreground">
              {caixas.data.encaminharPara === null
                ? "Outlook do escritório não conectado: conecte em Conexões para começar a ler."
                : caixas.data.lidoEm
                  ? `Outlook lido pela última vez em ${quando(caixas.data.lidoEm)}`
                  : "Outlook conectado, ainda não lido."}
            </p>
          )}
        </div>
        {!novo && (
          <Button className="h-8 text-xs" onClick={() => setNovo(true)}>
            Adicionar e-mail
          </Button>
        )}
      </header>
      {novo && <NovaCaixa aoFechar={() => setNovo(false)} />}
      <AvisoDeFalha consulta={caixas} />
      {caixas.isPending ? (
        <Carregando rotulo="Carregando e-mails">
          <div className="space-y-2 p-4">
            <Esqueleto className="h-12" />
            <Esqueleto className="h-12" />
          </div>
        </Carregando>
      ) : caixas.isLoadingError ? (
        <EstadoErro
          mensagem="Não foi possível carregar os e-mails."
          aoTentar={() => void caixas.refetch()}
        />
      ) : caixas.data.caixas.length === 0 ? (
        <EstadoVazio titulo="Nenhum e-mail cadastrado ainda">
          Cadastre o e-mail em que cada advogado recebe os avisos do PJe, e-SAJ ou Projudi. As
          movimentações passam a chegar sozinhas, já com o responsável.
        </EstadoVazio>
      ) : (
        <ul>
          {caixas.data.caixas.map((c) => (
            <LinhaDeCaixa key={c.id} caixa={c} encaminharPara={caixas.data.encaminharPara} />
          ))}
        </ul>
      )}
    </section>
  );
}
