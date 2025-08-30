const canvas = document.getElementById('canvas');
const ctx = canvas.getContext('2d');

function resizeCanvas() {
  canvas.width = canvas.clientWidth;
  canvas.height = canvas.clientHeight;
}
resizeCanvas();
window.addEventListener("resize", resizeCanvas);

let step = 0;
let antMoves = [];
let rooms = [];
let links = [];
let startRoom = "";
let endRoom = "";
let ants = {}; 
let isPlaying = false;

function setFont() {
  ctx.font = '15px "Roboto", sans-serif'; 
}
setFont()

// ---------------------------- Run ----------------------------
document.getElementById('initBtn').onclick = () => {
  const fileInput = document.getElementById('fileInput');
  const file = fileInput.files[0];
  if (!file) {
    alert("Please select a file first.");
    return;
  }

  const reader = new FileReader();
  reader.onload = () => {
    const fileContent = reader.result;  
    document.getElementById("inputData").textContent = fileContent;  
    
    const formData = new FormData();
    formData.append("file", file);

    fetch("/api/run", { method: "POST", body: formData })
      .then(res => res.json())
      .then(data => {
        if (data.error) {
          alert("Error: " + data.error);
          return;
        }
        rooms = normalizeRooms(data.rooms, canvas.width, canvas.height);
        links = data.links;
        antMoves = data.ant_moves;
        startRoom = data.start;
        endRoom = data.end;

        step = 0;
        ants = {};

        document.getElementById("solution").textContent = antMoves.join("\n");
        updateStepCounter();
        drawGraph(rooms, links, startRoom, endRoom);
      });
  };
  reader.readAsText(file);  
};

// ---------------------------- Play (автоматическая анимация) ----------------------------
document.getElementById('playBtn').onclick = () => {
  if (isPlaying) return;
  isPlaying = true;
  step = 0;
  ants = {};
  animateStep();
};

function animateStep() {
  if (step >= antMoves.length) {
    isPlaying = false;
    return;
  }

  const moves = antMoves[step].split(" ");
  const transitions = [];

  moves.forEach(move => {
    const [id, roomName] = move.split("-");
    const r = rooms.find(r => r.Name === roomName);
    if (!r) return;
    const target = { x: r.drawX, y: r.drawY };

    const startRoomObj = rooms.find(rr => rr.Name === startRoom);
    const startPos = { x: startRoomObj.drawX, y: startRoomObj.drawY };
    const start = ants[id] || startPos;

    transitions.push({ id, start, target });
  });

  let progress = 0;
  const duration = 500;
  const startTime = performance.now();

  function frame(now) {
    progress = (now - startTime) / duration;
    if (progress > 1) progress = 1;

    drawGraph(rooms, links, startRoom, endRoom);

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
      updateStepCounter();
      if (isPlaying) animateStep();
    }
  }

  requestAnimationFrame(frame);
}

// ---------------------------- Анимация для Next/Prev ----------------------------
function animateToStep(targetStep) {
  const newAnts = { ...ants };

  const moves = antMoves[targetStep].split(" ");
  moves.forEach(move => {
    const [id, roomName] = move.split("-");
    const r = rooms.find(r => r.Name === roomName);
    if (!r) return;
    newAnts[id] = { x: r.drawX, y: r.drawY };
  });

  const oldAnts = { ...ants };
  const duration = 500;
  const startTime = performance.now();

  function frame(now) {
    let progress = (now - startTime) / duration;
    if (progress > 1) progress = 1;

    drawGraph(rooms, links, startRoom, endRoom);

    Object.keys(newAnts).forEach(id => {
      const startRoomObj = rooms.find(rr => rr.Name === startRoom);
      const startPos = { x: startRoomObj.drawX, y: startRoomObj.drawY };
      const start = oldAnts[id] || startPos;
      const target = newAnts[id];

      const x = start.x + (target.x - start.x) * progress;
      const y = start.y + (target.y - start.y) * progress;

      ctx.fillStyle = "red";
      ctx.beginPath();
      ctx.arc(x, y, 6, 0, Math.PI * 2);
      ctx.fill();
      ctx.fillText(id, x + 10, y + 4);
    });

    if (progress < 1) {
      requestAnimationFrame(frame);
    } else {
      ants = newAnts;
      step = targetStep + 1; 
      updateStepCounter();
    }
  }

  requestAnimationFrame(frame);
}

// ---------------------------- Next/Prev ----------------------------
document.getElementById('nextBtn').onclick = () => {
  if (isPlaying) return;
  if (step < antMoves.length) {
    animateToStep(step);
  }
};

document.getElementById('prevBtn').onclick = () => {
  if (isPlaying) return;
  if (step > 0) {
    step -= 2;
    if (step < 0) step = 0;
    animateToStep(step);
  }
};

// ---------------------------- Step Counter ----------------------------
function updateStepCounter() {
  const counter = document.getElementById("stepCounter");
  counter.textContent = `Step: ${step} / ${antMoves.length}`;
}

// ---------------------------- Graph ----------------------------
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

// ---------------------------- Normalize ----------------------------
function normalizeRooms(rooms, width, height, padding = 50) {
  const xs = rooms.map(r => r.X);
  const ys = rooms.map(r => r.Y);
  const minX = Math.min(...xs), maxX = Math.max(...xs);
  const minY = Math.min(...ys), maxY = Math.max(...ys);

  const scaleX = (width - 2 * padding) / (maxX - minX || 1);
  const scaleY = (height - 2 * padding) / (maxY - minY || 1);
  const scale = Math.min(scaleX, scaleY);

  return rooms.map(r => ({
    ...r,
    drawX: (r.X - minX) * scale + padding,
    drawY: (r.Y - minY) * scale + padding
  }));
}
