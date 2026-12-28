// Copyright 2012 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

function initPlayground(transport) {
  'use strict';

  function text(node) {
    var s = '';
    for (var i = 0; i < node.childNodes.length; i++) {
      var n = node.childNodes[i];
      if (n.nodeType === 1) {
        if (n.tagName === 'BUTTON') continue;
        if (n.tagName === 'SPAN' && n.className === 'number') continue;
        if (n.tagName === 'DIV' || n.tagName === 'BR' || n.tagName === 'PRE') {
          s += '\n';
        }
        s += text(n);
        continue;
      }
      if (n.nodeType === 3) {
        s += n.nodeValue;
      }
    }
    return s.replace('\xA0', ' '); // replace non-breaking spaces
  }

  // When presenter notes are enabled, the index passed
  // here will identify the playground to be synced
  function init(code, index) {
    var output = document.createElement('div');
    var outpre = document.createElement('pre');
    var running;

    function onKill() {
      if (running) running.Kill();
      if (window.notesEnabled) updatePlayStorage('onKill', index);
    }

    var lastFull = false;

    // The output is either in the bottom half of the slide or attached to <body> to fill the whole screen
    function place(full) {
      lastFull = full;
      if (full) {
        output.classList.add('fullscreen');
        document.body.appendChild(output);
      } else {
        output.classList.remove('fullscreen');
        code.parentNode.insertBefore(output, button.nextSibling);
      }
    }

    // full is undefined for the notes handlers and the in-output Run button, which reuse the last mode
    function onRun(e, full) {
      var sk = e.shiftKey || localStorage.getItem('play-shiftKey') === 'true';
      if (running) running.Kill();
      place(full === undefined ? lastFull : full);
      output.style.display = 'block';
      outpre.textContent = '';
      button.style.display = 'none';
      var options = { Race: sk };
      running = transport.Run(text(code), PlaygroundOutput(outpre), options);
      if (window.notesEnabled) updatePlayStorage('onRun', index, e);
    }

    function onClose() {
      if (running) running.Kill();
      output.style.display = 'none';
      button.style.display = '';
      if (window.notesEnabled) updatePlayStorage('onClose', index);
    }

    if (window.notesEnabled) {
      playgroundHandlers.onRun.push(onRun);
      playgroundHandlers.onClose.push(onClose);
      playgroundHandlers.onKill.push(onKill);
    }

    var run1 = document.createElement('button');
    run1.textContent = 'Run';
    run1.className = 'run';
    run1.addEventListener('click', function(e) { onRun(e, false); }, false);
    var runFull = document.createElement('button');
    runFull.className = 'run run-full';
    runFull.title = 'Run fullscreen';
    runFull.innerHTML =
      '<svg width="14" height="14" viewBox="0 0 14 14" fill="none" stroke="currentColor" stroke-width="2" ' +
      'stroke-linecap="round" stroke-linejoin="round"><path d="M1 5V1h4M9 1h4v4M13 9v4H9M5 13H1V9"/></svg>';
    runFull.addEventListener('click', function(e) { onRun(e, true); }, false);
    var run2 = document.createElement('button');
    run2.className = 'run';
    run2.textContent = 'Run';
    run2.addEventListener('click', function(e) { onRun(e); }, false);
    var kill = document.createElement('button');
    kill.className = 'kill';
    kill.textContent = 'Kill';
    kill.addEventListener('click', onKill, false);
    var close = document.createElement('button');
    close.className = 'close';
    close.textContent = 'Close';
    close.addEventListener('click', onClose, false);

    var button = document.createElement('div');
    button.classList.add('buttons');
    button.appendChild(runFull);
    button.appendChild(run1);
    // Hack to simulate insertAfter
    code.parentNode.insertBefore(button, code.nextSibling);

    var buttons = document.createElement('div');
    buttons.classList.add('buttons');
    buttons.appendChild(run2);
    buttons.appendChild(kill);
    buttons.appendChild(close);

    output.classList.add('output');
    output.appendChild(buttons);
    output.appendChild(outpre);
    output.style.display = 'none';
    // not attached anywhere until the first run, see place()

    // Escape closes the output, and so does navigating to another slide
    document.addEventListener('keydown', function(e) {
      if (e.key === 'Escape' && output.style.display === 'block') onClose();
    });
    // right click anywhere closes it too, instead of opening the browser menu
    document.addEventListener('contextmenu', function(e) {
      if (output.style.display === 'block') {
        e.preventDefault();
        onClose();
      }
    });
    window.addEventListener('hashchange', function() {
      if (output.style.display === 'block') onClose();
    });
  }

  var play = document.querySelectorAll('div.playground');
  for (var i = 0; i < play.length; i++) {
    init(play[i], i);
  }
}
