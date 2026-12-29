import { getRouteApi, useNavigate } from "@tanstack/react-router";

import { TemplateDaConversa } from "@/features/caixa-de-entrada";
import { TelaDoFunil } from "@/features/funil";
import { ReunioesDeVenda } from "@/features/reuniao-de-venda";

import { LigacoesDoContato } from "../ligacoes-do-contato";

const rota = getRouteApi("/autenticada/funil-vendas");

// o envio de template da caixa, entregue ao painel do contato (spec 036, item 27)
function TemplateDoFunil(p: { conversaId: string; aoFechar: () => void }) {
  const { usuario } = rota.useRouteContext();
  return <TemplateDaConversa {...p} autorNome={usuario.nome} />;
}

export function RotaDoFunil() {
  const navegar = useNavigate();
  const { contato } = rota.useSearch();
  return (
    <TelaDoFunil
      contatoAberto={contato}
      template={TemplateDoFunil}
      ligacoes={LigacoesDoContato}
      reunioes={ReunioesDeVenda}
      aoVerConversa={(conversaId) =>
        void navegar({
          to: "/caixa",
          search: { aba: "todas", conversa: conversaId },
        })
      }
    />
  );
}
