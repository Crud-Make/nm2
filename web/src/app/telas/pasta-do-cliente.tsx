import { getRouteApi, useNavigate } from "@tanstack/react-router";

import { AssistenteDoEscritorio, ChatDaPasta } from "@/features/chat";
import { TelaDaPasta, useEventosDaPasta } from "@/features/controladoria";
import { EscanearNaPasta } from "@/features/documentos";

import { LigacoesDoContato } from "../ligacoes-do-contato";
import { MinutasDoContato } from "../minutas-do-contato";

const rota = getRouteApi("/autenticada/controladoria/$id");

// a pasta do cliente (spec 031-B e 071-B): a conversa da equipe e o scanner vêm de outras features
export function RotaPastaDoCliente() {
  const { id } = rota.useParams();
  const { aba } = rota.useSearch();
  const { usuario } = rota.useRouteContext();
  const navegar = useNavigate();
  // as mudanças da pasta intercaladas na conversa (spec 074, cenário 8)
  const eventos = useEventosDaPasta(id, usuario.id);
  return (
    <TelaDaPasta
      key={id}
      id={id}
      aba={aba}
      ligacoes={LigacoesDoContato}
      minutas={MinutasDoContato}
      escanear={EscanearNaPasta}
      admin={usuario.papel === "admin"}
      gestor={usuario.papel !== "atendente"}
      caco={(clienteId) => <AssistenteDoEscritorio clienteId={clienteId} />}
      conversa={
        <ChatDaPasta clienteId={id} euId={usuario.id} eventos={eventos} />
      }
      aoVoltar={() => void navegar({ to: "/controladoria" })}
      aoAbrirProcesso={(aberto) =>
        void navegar({ to: "/processos", search: { aberto } })
      }
      aoAbrirAudiencia={(a) =>
        void navegar({ to: "/audiencias/$id", params: { id: a } })
      }
      aoAbrirConversa={(conversa) =>
        void navegar({ to: "/caixa", search: { aba: "todas", conversa } })
      }
    />
  );
}
