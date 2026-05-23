import { useState, useEffect } from 'react';
import { OnboardingFlow } from './components/OnboardingFlow';
import { Dashboard } from './components/Dashboard';
import { StudySession } from './components/StudySession';
import { QuickStudySession } from './components/QuickStudySession';
import { CreateDeck } from './components/CreateDeck';
import { AIImport } from './components/AIImport';
import { PaywallScreen } from './components/PaywallScreen';
import { Toaster } from './components/ui/sonner';

export type Screen = 'onboarding' | 'dashboard' | 'study' | 'quick-study' | 'create' | 'edit' | 'ai-import' | 'paywall';

export type Theme = 'light' | 'dark';

export interface Flashcard {
  id: string;
  front: string;
  back: string;
  image?: string;
  nextReview: Date;
  interval: number;
  easeFactor: number;
  repetitions: number;
}

export interface Deck {
  id: string;
  name: string;
  description: string;
  cards: Flashcard[];
  color: string;
  createdAt: Date;
}

export interface UserData {
  hasCompletedOnboarding: boolean;
  isPremium: boolean;
  decks: Deck[];
  studyStreak: number;
  theme: Theme;
}

export default function App() {
  const [currentScreen, setCurrentScreen] = useState<Screen>('onboarding');
  const [selectedDeck, setSelectedDeck] = useState<Deck | null>(null);
  const [editingDeck, setEditingDeck] = useState<Deck | null>(null);
  const [userData, setUserData] = useState<UserData>({
    hasCompletedOnboarding: false,
    isPremium: false,
    decks: [],
    studyStreak: 0,
    theme: 'light',
  });

  // Load user data from localStorage
  useEffect(() => {
    const savedData = localStorage.getItem('sigmaCardsUserData');
    if (savedData) {
      const parsed = JSON.parse(savedData);
      // Convert date strings back to Date objects
      parsed.decks = parsed.decks.map((deck: any) => ({
        ...deck,
        createdAt: new Date(deck.createdAt),
        cards: deck.cards.map((card: any) => ({
          ...card,
          nextReview: new Date(card.nextReview),
        })),
      }));
      setUserData(parsed);
      if (parsed.hasCompletedOnboarding) {
        setCurrentScreen('dashboard');
      }
    }
  }, []);

  // Save user data to localStorage
  useEffect(() => {
    localStorage.setItem('sigmaCardsUserData', JSON.stringify(userData));
  }, [userData]);

  // Apply theme to document
  useEffect(() => {
    if (userData.theme === 'dark') {
      document.documentElement.classList.add('dark');
    } else {
      document.documentElement.classList.remove('dark');
    }
  }, [userData.theme]);

  const toggleTheme = () => {
    setUserData((prev) => ({
      ...prev,
      theme: prev.theme === 'light' ? 'dark' : 'light',
    }));
  };

  const handleOnboardingComplete = () => {
    // Create demo deck for first-time users
    const demoDeck: Deck = {
      id: 'demo-' + Date.now(),
      name: 'Spanish Basics',
      description: 'Essential Spanish vocabulary',
      color: 'bg-blue-500',
      createdAt: new Date(),
      cards: [
        {
          id: 'card-1',
          front: 'Hello',
          back: 'Hola',
          nextReview: new Date(),
          interval: 1,
          easeFactor: 2.5,
          repetitions: 0,
        },
        {
          id: 'card-2',
          front: 'Goodbye',
          back: 'Adiós',
          nextReview: new Date(),
          interval: 1,
          easeFactor: 2.5,
          repetitions: 0,
        },
        {
          id: 'card-3',
          front: 'Thank you',
          back: 'Gracias',
          nextReview: new Date(),
          interval: 1,
          easeFactor: 2.5,
          repetitions: 0,
        },
        {
          id: 'card-4',
          front: 'Please',
          back: 'Por favor',
          nextReview: new Date(),
          interval: 1,
          easeFactor: 2.5,
          repetitions: 0,
        },
        {
          id: 'card-5',
          front: 'Good morning',
          back: 'Buenos días',
          nextReview: new Date(),
          interval: 1,
          easeFactor: 2.5,
          repetitions: 0,
        },
      ],
    };

    setUserData({ 
      ...userData, 
      hasCompletedOnboarding: true,
      decks: [demoDeck],
    });
    setCurrentScreen('dashboard');
  };

  const handleCreateDeck = (deck: Deck) => {
    setUserData({ ...userData, decks: [...userData.decks, deck] });
    setCurrentScreen('dashboard');
  };

  const handleStudyDeck = (deck: Deck) => {
    setSelectedDeck(deck);
    setCurrentScreen('study');
  };

  const handleQuickStudy = () => {
    setCurrentScreen('quick-study');
  };

  const handleQuickStudyComplete = (updatedDecks: Deck[]) => {
    setUserData({ ...userData, decks: updatedDecks });
    setCurrentScreen('dashboard');
  };

  const handleUpdateDeck = (updatedDeck: Deck) => {
    setUserData({
      ...userData,
      decks: userData.decks.map((d) => (d.id === updatedDeck.id ? updatedDeck : d)),
    });
  };

  const handleDeleteDeck = (deckId: string) => {
    setUserData({
      ...userData,
      decks: userData.decks.filter((d) => d.id !== deckId),
    });
  };

  const handleOpenEditDeck = (deck: Deck) => {
    setEditingDeck(deck);
    setCurrentScreen('edit');
  };

  const handleSaveEditedDeck = (updatedDeck: Deck) => {
    setUserData({
      ...userData,
      decks: userData.decks.map((d) => (d.id === updatedDeck.id ? updatedDeck : d)),
    });
    setEditingDeck(null);
    setCurrentScreen('dashboard');
  };

  const handleUpgradeToPremium = () => {
    setUserData({ ...userData, isPremium: true });
    setCurrentScreen('dashboard');
  };

  const handleAIImportComplete = (cards: Omit<Flashcard, 'id' | 'nextReview' | 'interval' | 'easeFactor' | 'repetitions'>[]) => {
    // Navigate to create deck with pre-filled cards
    setCurrentScreen('create');
  };

  return (
    <div className="min-h-screen bg-gradient-to-br from-purple-50 via-blue-50 to-pink-50 dark:from-gray-950 dark:via-gray-900 dark:to-gray-950">
      <Toaster />
      
      {currentScreen === 'onboarding' && (
        <OnboardingFlow onComplete={handleOnboardingComplete} />
      )}

      {currentScreen === 'dashboard' && (
        <Dashboard
          userData={userData}
          onCreateDeck={() => setCurrentScreen('create')}
          onEditDeck={handleOpenEditDeck}
          onStudyDeck={handleStudyDeck}
          onQuickStudy={handleQuickStudy}
          onDeleteDeck={handleDeleteDeck}
          onAIImport={() => setCurrentScreen('ai-import')}
          onShowPaywall={() => setCurrentScreen('paywall')}
          onToggleTheme={toggleTheme}
        />
      )}

      {currentScreen === 'study' && selectedDeck && (
        <StudySession
          deck={selectedDeck}
          onComplete={(updatedDeck) => {
            handleUpdateDeck(updatedDeck);
            setCurrentScreen('dashboard');
          }}
          onBack={() => setCurrentScreen('dashboard')}
        />
      )}

      {currentScreen === 'quick-study' && (
        <QuickStudySession
          decks={userData.decks}
          onComplete={handleQuickStudyComplete}
          onBack={() => setCurrentScreen('dashboard')}
        />
      )}

      {currentScreen === 'create' && (
        <CreateDeck
          onSave={handleCreateDeck}
          onCancel={() => setCurrentScreen('dashboard')}
        />
      )}

      {currentScreen === 'edit' && editingDeck && (
        <CreateDeck
          initialDeck={editingDeck}
          onSave={handleSaveEditedDeck}
          onCancel={() => {
            setEditingDeck(null);
            setCurrentScreen('dashboard');
          }}
        />
      )}

      {currentScreen === 'ai-import' && (
        <AIImport
          isPremium={userData.isPremium}
          onComplete={handleAIImportComplete}
          onCancel={() => setCurrentScreen('dashboard')}
          onShowPaywall={() => setCurrentScreen('paywall')}
        />
      )}

      {currentScreen === 'paywall' && (
        <PaywallScreen
          onUpgrade={handleUpgradeToPremium}
          onClose={() => setCurrentScreen('dashboard')}
        />
      )}
    </div>
  );
}
