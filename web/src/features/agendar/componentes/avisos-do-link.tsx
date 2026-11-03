import type { ErroDoLink, Horario, Modalidade } from "../api/agendar";

const TITULO: Record<ErroDoLink, string> = {
  link_invalido: "Este link não é válido",
  expirado: "Este link expirou",
  ja_usado: "Seu atendimento já está marcado",
  horario_ocupado: "Esse horário acabou de ser ocupado",
  falha: "Não consegui abrir este link",
};

export function LinkIndisponivel({
  erro,
  marcadoPara,
}: {
  erro: ErroDoLink;
  marcadoPara?: string;
}) {
  const texto =
    erro === "ja_usado"
      ? `${marcadoPara ? `Está marcado para ${marcadoPara}. ` : ""}Se precisar mudar o horário, é só falar com a gente no WhatsApp.`
      : erro === "falha"
        ? "Verifique sua internet e abra o link de novo."
        : "Mande uma mensagem para o escritório no WhatsApp que a gente envia um link novo.";
  return (
    <div role={erro === "ja_usado" ? undefined : "alert"} className="py-6">
      <h1 className="mb-2 text-xl font-semibold">{TITULO[erro]}</h1>
      <p className="text-base text-muted-foreground">{texto}</p>
    </div>
  );
}

interface MarcadoProps {
  horario: Horario;
  modalidade: Modalidade;
  endereco: string;
}

export function AtendimentoMarcado({ horario, modalidade, endereco }: MarcadoProps) {
  return (
    <div role="status" className="py-6">
      <h1 className="mb-2 text-2xl font-semibold">Atendimento marcado</h1>
      <p className="mb-6 text-base text-muted-foreground">
        Mandamos a confirmação no seu WhatsApp também.
      </p>
      <p className="border-l-2 border-primary pl-3 text-lg font-medium">{horario.rotulo}</p>
      <p className="mt-2 pl-3.5 text-base text-muted-foreground">
        {modalidade === "telefone" ? "A equipe vai te ligar no seu WhatsApp." : endereco}
      </p>
    </div>
  );
}
