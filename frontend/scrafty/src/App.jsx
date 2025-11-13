import { useState } from "react";
import scraftyLogo from "./assets/logo.png";
import uceLogo from "./assets/logouce.png";
import { Bar } from "react-chartjs-2";
import {
  Chart as ChartJS,
  CategoryScale,
  LinearScale,
  BarElement,
  Title,
  Tooltip,
  Legend,
} from "chart.js";
import "./App.css";

ChartJS.register(
  CategoryScale,
  LinearScale,
  BarElement,
  Title,
  Tooltip,
  Legend
);

function App() {
  const [username, setUsername] = useState("");
  const [benfordData, setBenfordData] = useState([]);
  const [realData, setRealData] = useState([]);
  const [loading, setLoading] = useState(false);
  const [maxFollowers, setMaxFollowers] = useState(50); // valor por defecto

  const handleSubmit = async (e) => {
    e.preventDefault();
    if (!username || maxFollowers < 1) return;
    setLoading(true);

    try {
      const response = await fetch("http://localhost:8080/benford", {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({ username, max_followers: maxFollowers }),
      });
      const data = await response.json();

      setBenfordData(data.benford);
      setRealData(data.reales);
    } catch (error) {
      console.error(error);
      alert("Error al consultar la API");
    } finally {
      setLoading(false);
    }
  };

  const chartData = {
    labels: ["1", "2", "3", "4", "5", "6", "7", "8", "9"],
    datasets: [
      {
        label: "Ley de Benford (Usuarios Esperados)",
        data: benfordData,
        backgroundColor: "rgba(255, 206, 86, 0.6)",
      },
      {
        label: "Datos reales",
        data: realData,
        backgroundColor: "rgba(54, 162, 235, 0.6)",
      },
    ],
  };

  const options = {
    responsive: true,
    plugins: {
      legend: { position: "top" },
      title: { display: true, text: "Comparación con Ley de Benford" },
    },
    scales: {
      y: { beginAtZero: true, max: 35 },
    },
  };

  return (
    <>
      <nav className="navbar bg-dark border-bottom border-warning rounded-4 border-3">
        <div className="container-fluid d-flex align-items-center justify-content-between px-4 py-3">
          <div className="d-flex align-items-center gap-3">
            <img
              src={scraftyLogo}
              alt="Logo"
              height="190"
              className="d-inline-block align-text-top rounded-3 shadow-sm p-2"
            />
            <div className="d-flex flex-column text-warning lh-1">
              <span
                style={{
                  fontSize: "100px",
                  fontWeight: "800",
                  letterSpacing: "2px",
                }}
              >
                SCRAFTY
              </span>
              <span
                style={{
                  fontSize: "30px",
                  color: "#f8f9fa",
                  marginTop: "-4px",
                }}
              >
                Instagram Bot Detector
              </span>
            </div>
          </div>
          <div className="d-flex align-items-center gap-3">
            <img
              src={uceLogo}
              alt="Logo"
              height="190"
              className="d-inline-block align-text-top rounded-3 shadow-sm p-2"
            />
          </div>
        </div>
      </nav>

      <div className="container text-center mt-5 bg-dark rounded-4 pt-3 pb-5 border-bottom border-warning border-3">
        <h1 className="fw-bold mb-4 text-warning">
          Analiza una cuenta de Instagram
        </h1>
        <p className="fs-5 mb-5 text-white">
          Descubre si un perfil es genuino o si parece generado por un bot
        </p>

        <form
          className="row justify-content-center g-3"
          onSubmit={handleSubmit}
        >
          <div className="col-md-6 col-sm-8">
            <input
              type="text"
              className="form-control form-control-lg text-center"
              placeholder="Ingresa el usuario de Instagram"
              value={username}
              onChange={(e) => setUsername(e.target.value)}
            />
          </div>

          <div className="col-md-3 col-sm-4">
            <input
              type="number"
              className="form-control form-control-lg text-center"
              placeholder="Máx seguidores"
              value={maxFollowers}
              onChange={(e) => setMaxFollowers(Number(e.target.value))}
              min={1}
            />
          </div>

          <div className="col-auto">
            <button
              type="submit"
              className="btn btn-warning btn-lg fw-bold shadow-sm"
              disabled={loading}
            >
              {loading ? "Analizando..." : "Analizar"}
            </button>
          </div>
        </form>

        {benfordData.length > 0 && realData.length > 0 && (
          <>
            <div className="mt-4 text-white">
              <p>
                <strong>Usuario Analizado:</strong> {username} <br />
                <strong>Total de seguidores analizados:</strong>{" "}
                {realData.reduce((a, b) => a + b, 0)}
              </p>
            </div>
            <div className="mt-5">
              <h3 className="text-warning mb-3">Gráfica de Benford</h3>
              <Bar data={chartData} options={options} />
            </div>
          </>
        )}
      </div>
    </>
  );
}

export default App;
