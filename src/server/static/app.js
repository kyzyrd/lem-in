const canvas = document.getElementById('canvas');
const ctx = canvas.getContext('2d');

canvas.width = canvas.clientWidth;
canvas.height = canvas.clientHeight;

//--------------------------------------------------------------------------------------|

document.getElementById('runBtn').onclick = () => {
  const fileInput = document.getElementById('fileInput');
  const file = fileInput.files[0];
  if (!file) {
    alert("Please select a file first.");
    return;
  }

  // читаем файл для вывода входных данных
  const reader = new FileReader();
  reader.onload = e => {
    document.getElementById("inputData").textContent = e.target.result;
  };
  reader.readAsText(file);

  const formData = new FormData();
  formData.append("file", file);

  fetch("/api/run", { method: "POST", body: formData })
    .then(res => res.json())
    .then(data => {
      if (data.error) {
        alert("Error: " + data.error);
        return;
      }

      // показываем решение и шаги
      document.getElementById("solution").textContent = data.ant_moves.join("\n");
      document.getElementById("stepsCount").textContent = 
        `Количество шагов: ${data.ant_moves.length}`;

      const normalizedRooms = normalizeRooms(data.rooms, canvas.width, canvas.height);
      drawGraph(normalizedRooms, data.links, data.start, data.end);
      animateAnts(normalizedRooms, data.ant_moves, data.links, data.start, data.end);
    });
};

//--------------------------------------------------------------------------------------|

function drawGraph(rooms, links, start, end) {
  ctx.clearRect(0, 0, canvas.width, canvas.height);
  ctx.fillStyle = "black";

  links.forEach(link => {
    const a = rooms.find(r => r.Name === link[0]);
    const b = rooms.find(r => r.Name === link[1]);
    ctx.beginPath();
    ctx.moveTo(a.drawX, a.drawY);
    ctx.lineTo(b.drawX, b.drawY);
    ctx.stroke();
  });

  rooms.forEach(r => {
    ctx.beginPath();

    let radius = 10;
    ctx.fillStyle = "black";

    if (r.Name === start || r.Name === end) {
      radius = 16;           
      ctx.fillStyle = "yellow";
    }

    ctx.arc(r.drawX, r.drawY, radius, 0, Math.PI * 2);
    ctx.fill();
    ctx.stroke();
    ctx.fillStyle = "black";
    ctx.fillText(r.Name, r.drawX + radius + 4, r.drawY - radius);
  });
}

//--------------------------------------------------------------------------------------|

function animateAnts(rooms, ant_moves, links, start, end) {
  const ants = {}; 
  let step = 0;

  function animateStep() {
    if (step >= ant_moves.length) return;

    const moves = ant_moves[step].split(" ");
    const transitions = [];

    moves.forEach(move => {
      const [id, roomName] = move.split("-");
      const targetRoom = rooms.find(r => r.Name === roomName);
      if (!targetRoom) return;

      const target = { x: targetRoom.drawX, y: targetRoom.drawY };

      let startPos;
      if (!ants[id]) {
        // --- Муравей появляется впервые ---
        const startRoom = rooms.find(r => r.Name === start);
        startPos = { x: startRoom.drawX, y: startRoom.drawY };
      } else {
        // --- Муравей продолжает движение ---
        startPos = ants[id];
      }

      transitions.push({ id, start: startPos, target });
    });

    let progress = 0;
    const duration = 600; // скорость анимации
    const startTime = performance.now();

    function frame(now) {
      progress = (now - startTime) / duration;
      if (progress > 1) progress = 1;

      ctx.clearRect(0, 0, canvas.width, canvas.height);
      drawGraph(rooms, links, start, end);

      transitions.forEach(t => {
        const x = t.start.x + (t.target.x - t.start.x) * progress;
        const y = t.start.y + (t.target.y - t.start.y) * progress;

        ctx.fillStyle = "red";
        ctx.beginPath();
        ctx.arc(x, y, 6, 0, Math.PI * 2);
        ctx.fill();
        ctx.fillText(t.id, x + 10, y + 4);

        if (progress === 1) ants[t.id] = t.target;
      });

      if (progress < 1) {
        requestAnimationFrame(frame);
      } else {
        step++;
        requestAnimationFrame(animateStep);
      }
    }

    requestAnimationFrame(frame);
  }

  animateStep();
}

//--------------------------------------------------------------------------------------|

function normalizeRooms(rooms, width, height, padding=50) {
  const xs = rooms.map(r => r.X);
  const ys = rooms.map(r => r.Y);
  const minX = Math.min(...xs), maxX = Math.max(...xs);
  const minY = Math.min(...ys), maxY = Math.max(...ys);

  const scaleX = (width - 2*padding) / (maxX - minX || 1);
  const scaleY = (height - 2*padding) / (maxY - minY || 1);
  const scale = Math.min(scaleX, scaleY);

  return rooms.map(r => ({
    ...r,
    drawX: (r.X - minX) * scale + padding,
    drawY: (r.Y - minY) * scale + padding
  }));
}

