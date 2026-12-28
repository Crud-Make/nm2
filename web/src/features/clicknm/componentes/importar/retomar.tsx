import { useState } from "react";

import { Button } from "@/ui/button";

import { useConexaoClickUp } from "../../api/conexao-clickup";
import { useRetomarImportacao, type Importacao } from "../../api/importacoes";
import { ErroPerto } from "../erro-perto";
import { CaixaDoCaco } from "./caixa-do-caco";
import { ImportarAgora } from "./previa";
import { erroDoCadastrado } from "./textos";

const COM_MARCO =
  "Trazer o que mudou busca só as tarefas alteradas no ClickUp desde a última sincronização. Reler tudo busca todas de novo.";
// sem marco, a API relê tudo nos dois botões (spec 102, cenário 5)
const SEM_MARCO =
  "Esta importação ainda não tem uma sincronização sem falhas: as duas opções releem tudo.";
const PELA_PREVIA =
  "As duas começam pela contagem e só gravam depois que você confirmar. O que a equipe editou no NM fica: se a tarefa mudou nos dois lados, vira conflito e nada dela é gravado.";

// a importação parada: uma caixa do Caco só, antes dos botões, e todos eles mandam o que está nela
export function Retomar({ importacao: i }: { importacao: Importacao }) {
  // sem mexer na caixa, vale o que a importação guardou
  const [escolha, setEscolha] = useState<boolean>();
  const indexarNoCaco = escolha ?? i.indexarNoCaco === true;
  return (
    <div className="flex flex-col gap-3">
      <CaixaDoCaco id={`caco-${i.id}`} marcado={indexarNoCaco} aoMudar={setEscolha} />
      <div className="flex flex-wrap items-start gap-2">
        {i.estado === "aguardando" && i.previa !== undefined && (
          <ImportarAgora id={i.id} itens={i.previa.itens} indexarNoCaco={indexarNoCaco} />
        )}
        <RodarDeNovo importacao={i} indexarNoCaco={indexarNoCaco} />
      </div>
    </div>
  );
}

interface RodarProps {
  importacao: Importacao;
  indexarNoCaco: boolean;
}

// falhou retoma do cursor; aguardando conta de novo; concluída traz o que mudou ou, a pedido, relê tudo
function RodarDeNovo({ importacao: i, indexarNoCaco }: RodarProps) {
  const semToken = useConexaoClickUp().data?.cadastrada !== true;
  const retomar = useRetomarImportacao(i.id);
  const parado = retomar.isPending || semToken;
  const concluida = i.estado === "concluida";
  const rotulo = concluida
    ? "Trazer o que mudou"
    : i.estado === "falhou"
      ? "Retomar"
      : "Contar de novo";
  return (
    <div className="flex flex-col gap-2">
      <div className="flex flex-wrap gap-2">
        <Button
          variante={i.estado === "aguardando" ? "contorno" : "padrao"}
          disabled={parado}
          onClick={() => retomar.mutate({ completa: false, indexarNoCaco })}
        >
          {retomar.isPending ? "Enviando…" : rotulo}
        </Button>
        {concluida && (
          <Button
            variante="contorno"
            disabled={parado}
            onClick={() => retomar.mutate({ completa: true, indexarNoCaco })}
          >
            Reler tudo
          </Button>
        )}
      </div>
      {concluida && <Explicacao comMarco={i.sincronizadaAte !== undefined} />}
      <ErroPerto
        texto={erroDoCadastrado(retomar.error, "Não foi possível enviar. Tente de novo.")}
      />
    </div>
  );
}

function Explicacao({ comMarco }: { comMarco: boolean }) {
  return (
    <div className="flex flex-col gap-1 text-[13px] text-muted-foreground">
      <p>{comMarco ? COM_MARCO : SEM_MARCO}</p>
      <p>{PELA_PREVIA}</p>
    </div>
  );
}
