// Configuration
const API_BASE_URL = 'http://localhost:8888/api';
const DEFAULT_USER_ID = 1;

// DOM Elements
const ideaForm = document.getElementById('idea-form');
const submitBtn = document.getElementById('submit-btn');
const analysisResults = document.getElementById('analysis-results');
const loadingState = document.getElementById('loading-state');
const errorMessage = document.getElementById('error-message');
const ideasList = document.getElementById('ideas-list');
const emptyState = document.getElementById('empty-state');
const tabButtons = document.querySelectorAll('.tab-button');
const tabContents = document.querySelectorAll('.tab-content');
const detailModal = document.getElementById('detail-modal');
const modalClose = document.querySelector('.modal-close');

let currentAnalysisData = null;

// ===== Tab Navigation =====
document.querySelectorAll('.tab-button').forEach(button => {
    button.addEventListener('click', (e) => {
        const tabName = e.target.dataset.tab;
        switchTab(tabName);
    });
});

function switchTab(tabName) {
    // Update active button
    document.querySelectorAll('.tab-button').forEach(btn => {
        btn.classList.remove('active');
    });
    document.querySelector(`[data-tab="${tabName}"]`).classList.add('active');

    // Update active tab content
    document.querySelectorAll('.tab-content').forEach(content => {
        content.classList.remove('active');
    });
    document.getElementById(tabName).classList.add('active');

    // Load ideas when switching to dashboard
    if (tabName === 'dashboard') {
        loadIdeasDashboard();
    }
}

// ===== Form Submission =====
ideaForm.addEventListener('submit', async (e) => {
    e.preventDefault();

    const title = document.getElementById('title').value.trim();
    const description = document.getElementById('description').value.trim();
    const targetMarket = document.getElementById('target-market').value.trim();
    const budgetStr = document.getElementById('budget').value.trim();
    const budget = budgetStr ? parseInt(budgetStr) : null;

    // Validate
    if (!title || !description) {
        showError('Title and description are required');
        return;
    }

    const payload = {
        title,
        description,
        target_market: targetMarket || undefined,
        estimated_budget: budget
    };

    await submitIdea(payload);
});

async function submitIdea(payload) {
    try {
        showLoading(true);
        hideError();

        const response = await fetch(`${API_BASE_URL}/analyze`, {
            method: 'POST',
            headers: {
                'Content-Type': 'application/json',
            },
            body: JSON.stringify(payload)
        });

        if (!response.ok) {
            throw new Error(`API Error: ${response.statusText}`);
        }

        const data = await response.json();

        if (!data.success || !data.data) {
            throw new Error(data.error || 'Invalid response format');
        }

        currentAnalysisData = data.data;
        displayAnalysisResults(data.data);

    } catch (error) {
        console.error('Error:', error);
        showError(`Failed to analyze idea: ${error.message}`);
    } finally {
        showLoading(false);
    }
}

// ===== Display Analysis Results =====
function displayAnalysisResults(result) {
    const analysis = result.raw_ai_response;

    // Update score
    const scoreValue = analysis.feasibility_score;
    document.getElementById('score-value').textContent = scoreValue;
    document.getElementById('score-description').textContent = getScoreDescription(scoreValue);

    // Update text content
    document.getElementById('executive-summary').textContent = analysis.executive_summary;
    document.getElementById('problem-summary').textContent = analysis.problem_summary;
    document.getElementById('target-market-analysis').textContent = analysis.target_market_analysis;
    document.getElementById('monetization-strategy').textContent = analysis.monetization_strategy;
    document.getElementById('risk-analysis').textContent = analysis.risk_analysis;

    // Update SWOT lists
    updateSWOTList('swot-strengths', analysis.swot.strengths);
    updateSWOTList('swot-weaknesses', analysis.swot.weaknesses);
    updateSWOTList('swot-opportunities', analysis.swot.opportunities);
    updateSWOTList('swot-threats', analysis.swot.threats);

    // Show results
    analysisResults.classList.remove('hidden');
    // Scroll to results
    setTimeout(() => {
        analysisResults.scrollIntoView({ behavior: 'smooth' });
    }, 100);
}

function updateSWOTList(elementId, items) {
    const ul = document.getElementById(elementId);
    ul.innerHTML = '';
    if (items && items.length > 0) {
        items.forEach(item => {
            const li = document.createElement('li');
            li.textContent = item;
            ul.appendChild(li);
        });
    }
}

function getScoreDescription(score) {
    if (score >= 9) return '🌟 Excellent - Very promising';
    if (score >= 7) return '👍 Good - Viable opportunity';
    if (score >= 5) return '⚖️ Fair - Requires refinement';
    if (score >= 3) return '⚠️ Challenging - Significant obstacles';
    return '❌ Not promising - Major concerns';
}

// ===== Dashboard =====
async function loadIdeasDashboard() {
    try {
        const response = await fetch(`${API_BASE_URL}/ideas?user_id=${DEFAULT_USER_ID}`);
        const data = await response.json();

        if (!data.success) {
            showError('Failed to load ideas');
            return;
        }

        const ideas = data.data || [];

        if (ideas.length === 0) {
            ideasList.classList.add('hidden');
            emptyState.classList.remove('hidden');
            return;
        }

        ideasList.classList.remove('hidden');
        emptyState.classList.add('hidden');
        ideasList.innerHTML = '';

        ideas.forEach(idea => {
            const card = createIdeaCard(idea);
            ideasList.appendChild(card);
        });

    } catch (error) {
        console.error('Error loading ideas:', error);
        showError('Failed to load ideas');
    }
}

function createIdeaCard(idea) {
    const card = document.createElement('div');
    card.className = 'idea-card';
    card.innerHTML = `
        <h4>${escapeHtml(idea.title)}</h4>
        <p>${escapeHtml(idea.description.substring(0, 150) + '...')}</p>
        <div class="idea-meta">
            <div class="score-badge" data-idea-id="${idea.id}">
                Loading score...
            </div>
            <div class="idea-date">${formatDate(idea.created_at)}</div>
        </div>
    `;

    card.addEventListener('click', () => showIdeaDetail(idea.id));

    // Load and display score
    loadIdeaScore(idea.id, card);

    return card;
}

async function loadIdeaScore(ideaId, cardElement) {
    try {
        const response = await fetch(`${API_BASE_URL}/ideas/${ideaId}/analysis`);
        const data = await response.json();

        if (data.success && data.data) {
            const score = data.data.feasibility_score;
            const badge = cardElement.querySelector('.score-badge');
            badge.textContent = `📊 Feasibility: ${score}/10`;
        }
    } catch (error) {
        console.error('Error loading score:', error);
    }
}

async function showIdeaDetail(ideaId) {
    try {
        const response = await fetch(`${API_BASE_URL}/ideas/${ideaId}`);
        const data = await response.json();

        if (!data.success || !data.data) {
            showError('Failed to load idea details');
            return;
        }

        const { idea, analysis } = data.data;

        if (!analysis) {
            showError('No analysis found for this idea');
            return;
        }

        const modalContent = document.getElementById('modal-body');
        const analysisData = analysis.raw_ai_response || analysis;

        modalContent.innerHTML = `
            <h2>${escapeHtml(idea.title)}</h2>
            <p><strong>Description:</strong> ${escapeHtml(idea.description)}</p>
            
            <div class="score-card">
                <div class="score-circle">
                    <span class="score-number">${analysisData.feasibility_score}</span>
                    <span class="score-label">/10</span>
                </div>
                <div class="score-details">
                    <h4>Feasibility Score</h4>
                    <p>${getScoreDescription(analysisData.feasibility_score)}</p>
                </div>
            </div>

            <div class="result-card">
                <h4>Executive Summary</h4>
                <p>${escapeHtml(analysisData.executive_summary)}</p>
            </div>

            <div class="result-card">
                <h4>Problem Statement</h4>
                <p>${escapeHtml(analysisData.problem_summary)}</p>
            </div>

            <div class="result-card">
                <h4>Target Market Analysis</h4>
                <p>${escapeHtml(analysisData.target_market_analysis)}</p>
            </div>

            <div class="result-card swot-card">
                <h4>SWOT Analysis</h4>
                <div class="swot-grid">
                    <div class="swot-item strengths">
                        <h5>💪 Strengths</h5>
                        <ul>${createListHTML(analysisData.swot.strengths)}</ul>
                    </div>
                    <div class="swot-item weaknesses">
                        <h5>⚠️ Weaknesses</h5>
                        <ul>${createListHTML(analysisData.swot.weaknesses)}</ul>
                    </div>
                    <div class="swot-item opportunities">
                        <h5>🎯 Opportunities</h5>
                        <ul>${createListHTML(analysisData.swot.opportunities)}</ul>
                    </div>
                    <div class="swot-item threats">
                        <h5>🚨 Threats</h5>
                        <ul>${createListHTML(analysisData.swot.threats)}</ul>
                    </div>
                </div>
            </div>

            <div class="result-card">
                <h4>Monetization Strategy</h4>
                <p>${escapeHtml(analysisData.monetization_strategy)}</p>
            </div>

            <div class="result-card">
                <h4>Risk Analysis</h4>
                <p>${escapeHtml(analysisData.risk_analysis)}</p>
            </div>
        `;

        detailModal.classList.remove('hidden');
    } catch (error) {
        console.error('Error loading detail:', error);
        showError('Failed to load idea details');
    }
}

// ===== Modal Management =====
modalClose.addEventListener('click', () => {
    detailModal.classList.add('hidden');
});

detailModal.addEventListener('click', (e) => {
    if (e.target === detailModal) {
        detailModal.classList.add('hidden');
    }
});

document.getElementById('save-analysis-btn').addEventListener('click', () => {
    if (currentAnalysisData) {
        const dataStr = JSON.stringify(currentAnalysisData, null, 2);
        const dataBlob = new Blob([dataStr], { type: 'application/json' });
        const url = URL.createObjectURL(dataBlob);
        const link = document.createElement('a');
        link.href = url;
        link.download = `analysis-${new Date().toISOString().slice(0, 10)}.json`;
        link.click();
        URL.revokeObjectURL(url);
    }
});

// ===== Utility Functions =====
function showLoading(show) {
    if (show) {
        loadingState.classList.remove('hidden');
        analysisResults.classList.add('hidden');
        submitBtn.disabled = true;
        const btnText = submitBtn.querySelector('.btn-text');
        const btnLoader = submitBtn.querySelector('.btn-loader');
        if (btnText) btnText.classList.add('hidden');
        if (btnLoader) btnLoader.classList.remove('hidden');
    } else {
        loadingState.classList.add('hidden');
        submitBtn.disabled = false;
        const btnText = submitBtn.querySelector('.btn-text');
        const btnLoader = submitBtn.querySelector('.btn-loader');
        if (btnText) btnText.classList.remove('hidden');
        if (btnLoader) btnLoader.classList.add('hidden');
    }
}

function showError(message) {
    errorMessage.textContent = message;
    errorMessage.classList.remove('hidden');
}

function hideError() {
    errorMessage.classList.add('hidden');
}

function createListHTML(items) {
    if (!items || items.length === 0) return '<li>No items</li>';
    return items.map(item => `<li>${escapeHtml(item)}</li>`).join('');
}

function escapeHtml(text) {
    const div = document.createElement('div');
    div.textContent = text;
    return div.innerHTML;
}

function formatDate(dateString) {
    const date = new Date(dateString);
    return date.toLocaleDateString('en-US', { 
        year: 'numeric', 
        month: 'short', 
        day: 'numeric',
        hour: '2-digit',
        minute: '2-digit'
    });
}

// ===== Initialize =====
document.addEventListener('DOMContentLoaded', () => {
    console.log('AI Business Idea Validator loaded');
    // Optional: load dashboard on page load
    // loadIdeasDashboard();
});
