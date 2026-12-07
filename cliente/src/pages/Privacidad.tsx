export function PrivacidadPage() {
  return (
    <div className="card">
      <div className="page-header" style={{ marginBottom: "0.75rem" }}>
        <div>
          <h1>Aviso de privacidad</h1>
          <p className="page-subtitle">
            En RentCar aplicamos la Ley Orgánica de Protección de Datos Personales del Ecuador y solicitamos únicamente la información indispensable para operar tus reservas.
          </p>
        </div>
        <span className="badge ok">LOPDP Ecuador</span>
      </div>

      <div className="privacy-grid">
        <section className="privacy-item">
          <h2>Qué datos pedimos</h2>
          <p className="muted" style={{ margin: 0 }}>
            Solicitamos únicamente tu nombre de usuario, correo electrónico opcional, contraseña cifrada y los datos de tu reserva (vehículo y fechas). Nunca solicitamos tu número de cédula ni datos bancarios reales.
          </p>
        </section>

        <section className="privacy-item">
          <h2>Para qué los usamos</h2>
          <p className="muted" style={{ margin: 0 }}>
            Utilizamos tus datos exclusivamente para gestionar tu cuenta, procesar tus reservas de vehículos, enviarte avisos en tiempo real sobre el estado de tus solicitudes y aplicar cupones promocionales.
          </p>
        </section>

        <section className="privacy-item">
          <h2>Quién los ve</h2>
          <p className="muted" style={{ margin: 0 }}>
            Tus reservas solo son visibles para ti y para el personal autorizado de RentCar (rol agente) encargado de confirmar y entregar los vehículos. No vendemos ni cedemos tus datos a terceros.
          </p>
        </section>

        <section className="privacy-item">
          <h2>Analítica</h2>
          <p className="muted" style={{ margin: 0 }}>
            Este sitio utiliza una analítica web de terceros (Cloudflare Web Analytics, sin cookies) para medir visitas agregadas y el origen de llegada desde redes sociales, sin identificarte personalmente.
          </p>
        </section>

        <section className="privacy-item">
          <h2>Inteligencia artificial</h2>
          <p className="muted" style={{ margin: 0 }}>
            Cuando utilizas el asistente para interpretar una frase de reserva, únicamente el texto que escribes en ese campo y el catálogo público de vehículos pasan por un proveedor externo de inteligencia artificial (Google Gemini o Groq). En su nivel gratuito, el proveedor puede utilizar esos textos para mejorar sus servicios; no incluimos tu nombre ni tu correo en esa llamada.
          </p>
        </section>

        <section className="privacy-item">
          <h2>Contacto</h2>
          <p className="muted" style={{ margin: 0 }}>
            Al registrarte puedes elegir de forma totalmente opcional si aceptas ser contactado para una pregunta breve sobre tu experiencia. Si deseas actualizar o eliminar tus datos, escríbenos a soporte@rentcar-uleam.example.
          </p>
        </section>
      </div>
    </div>
  );
}
