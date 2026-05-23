import { useState } from 'react';
import { ArrowLeft, Plus, Trash2, Save, ImagePlus, X } from 'lucide-react';
import { Button } from './ui/button';
import { Card } from './ui/card';
import { Input } from './ui/input';
import { Textarea } from './ui/textarea';
import { Label } from './ui/label';
import { Deck } from '../App';
import { toast } from 'sonner@2.0.3';

interface CreateDeckProps {
  onSave: (deck: Deck) => void;
  onCancel: () => void;
  initialDeck?: Deck;
}

const colors = [
  'bg-purple-500',
  'bg-blue-500',
  'bg-pink-500',
  'bg-green-500',
  'bg-orange-500',
  'bg-red-500',
  'bg-indigo-500',
  'bg-teal-500',
];

type EditableCard = {
  id?: string;
  front: string;
  back: string;
  image?: string;
  nextReview?: Date;
  interval?: number;
  easeFactor?: number;
  repetitions?: number;
};

export function CreateDeck({ onSave, onCancel, initialDeck }: CreateDeckProps) {
  const isEditing = Boolean(initialDeck);
  const [name, setName] = useState(initialDeck?.name ?? '');
  const [description, setDescription] = useState(initialDeck?.description ?? '');
  const [selectedColor, setSelectedColor] = useState(initialDeck?.color ?? colors[0]);
  const [cards, setCards] = useState<EditableCard[]>(
    initialDeck?.cards.length
      ? initialDeck.cards.map((card) => ({ ...card }))
      : [{ front: '', back: '' }],
  );

  const handleAddCard = () => {
    setCards([
      ...cards,
      {
        front: '',
        back: '',
        nextReview: new Date(),
        interval: 1,
        easeFactor: 2.5,
        repetitions: 0,
      },
    ]);
  };

  const handleRemoveCard = (index: number) => {
    if (cards.length > 1) {
      setCards(cards.filter((_, i) => i !== index));
    }
  };

  const handleCardChange = (index: number, field: 'front' | 'back', value: string) => {
    const newCards = [...cards];
    newCards[index][field] = value;
    setCards(newCards);
  };

  const handleImageUpload = (index: number, file?: File) => {
    if (!file) return;
    if (!file.type.startsWith('image/')) {
      toast.error('Please select an image file');
      return;
    }
    if (file.size > 2 * 1024 * 1024) {
      toast.error('Image is too large. Please use files under 2MB.');
      return;
    }

    const reader = new FileReader();
    reader.onload = () => {
      const result = typeof reader.result === 'string' ? reader.result : undefined;
      if (!result) return;
      const newCards = [...cards];
      newCards[index].image = result;
      setCards(newCards);
    };
    reader.readAsDataURL(file);
  };

  const handleRemoveImage = (index: number) => {
    const newCards = [...cards];
    delete newCards[index].image;
    setCards(newCards);
  };

  const handleSave = () => {
    if (!name.trim()) {
      toast.error('Please enter a deck name');
      return;
    }

    const validCards = cards.filter((card) => card.front.trim() && card.back.trim());
    if (validCards.length === 0) {
      toast.error('Please add at least one complete card');
      return;
    }

    const deck: Deck = {
      id: initialDeck?.id ?? Date.now().toString(),
      name: name.trim(),
      description: description.trim(),
      color: selectedColor,
      createdAt: initialDeck?.createdAt ?? new Date(),
      cards: validCards.map((card) => ({
        id: card.id ?? Math.random().toString(36).substr(2, 9),
        front: card.front.trim(),
        back: card.back.trim(),
        image: card.image,
        nextReview: card.nextReview ?? new Date(),
        interval: card.interval ?? 1,
        easeFactor: card.easeFactor ?? 2.5,
        repetitions: card.repetitions ?? 0,
      })),
    };

    onSave(deck);
    toast.success(isEditing ? 'Deck updated successfully!' : 'Deck created successfully!');
  };

  return (
    <div className="min-h-screen bg-white dark:bg-gray-950">
      {/* Header */}
      <div className="sticky top-0 bg-white dark:bg-gray-950 border-b border-gray-200 dark:border-gray-800 px-4 py-4 flex items-center gap-3 z-10">
        <Button variant="ghost" size="sm" onClick={onCancel}>
          <ArrowLeft className="w-5 h-5" />
        </Button>
        <h1 className="flex-1 text-gray-900 dark:text-gray-100">
          {isEditing ? 'Edit Deck' : 'Create Deck'}
        </h1>
        <Button onClick={handleSave} size="sm" className="bg-purple-600 hover:bg-purple-700 dark:bg-purple-700 dark:hover:bg-purple-800">
          <Save className="w-4 h-4 mr-2" />
          Save
        </Button>
      </div>

      <div className="p-6 space-y-6">
        {/* Deck Info */}
        <Card className="p-4 space-y-4 dark:bg-gray-900 dark:border-gray-800">
          <div>
            <Label htmlFor="deck-name">Deck Name</Label>
            <Input
              id="deck-name"
              value={name}
              onChange={(e) => setName(e.target.value)}
              placeholder="e.g., Spanish Vocabulary"
              className="mt-1"
            />
          </div>

          <div>
            <Label htmlFor="deck-description">Description (optional)</Label>
            <Textarea
              id="deck-description"
              value={description}
              onChange={(e) => setDescription(e.target.value)}
              placeholder="What will you learn in this deck?"
              className="mt-1 resize-none"
              rows={2}
            />
          </div>

          <div>
            <Label>Deck Color</Label>
            <div className="flex gap-2 mt-2">
              {colors.map((color) => (
                <button
                  key={color}
                  onClick={() => setSelectedColor(color)}
                  className={`w-10 h-10 rounded-lg ${color} transition-transform ${
                    selectedColor === color ? 'ring-2 ring-offset-2 ring-purple-600 scale-110' : ''
                  }`}
                />
              ))}
            </div>
          </div>
        </Card>

        {/* Cards */}
        <div>
          <div className="flex items-center justify-between mb-3">
            <h2 className="text-gray-900 dark:text-gray-100">Flashcards</h2>
            <Button onClick={handleAddCard} size="sm" variant="outline">
              <Plus className="w-4 h-4 mr-1" />
              Add Card
            </Button>
          </div>

          <div className="space-y-3">
            {cards.map((card, index) => (
              <Card key={index} className="p-4 dark:bg-gray-900 dark:border-gray-800">
                <div className="flex items-start justify-between mb-3">
                  <span className="text-gray-500 dark:text-gray-400">Card {index + 1}</span>
                  {cards.length > 1 && (
                    <Button
                      variant="ghost"
                      size="sm"
                      onClick={() => handleRemoveCard(index)}
                      className="text-red-600 hover:text-red-700 hover:bg-red-50 dark:text-red-400 dark:hover:text-red-300 dark:hover:bg-red-950 -mr-2 -mt-2"
                    >
                      <Trash2 className="w-4 h-4" />
                    </Button>
                  )}
                </div>
                <div className="space-y-3">
                  <div>
                    <Label htmlFor={`front-${index}`}>Front</Label>
                    <Textarea
                      id={`front-${index}`}
                      value={card.front}
                      onChange={(e) => handleCardChange(index, 'front', e.target.value)}
                      placeholder="Question or term"
                      className="mt-1 resize-none"
                      rows={2}
                    />
                  </div>
                  <div>
                    <Label htmlFor={`back-${index}`}>Back</Label>
                    <Textarea
                      id={`back-${index}`}
                      value={card.back}
                      onChange={(e) => handleCardChange(index, 'back', e.target.value)}
                      placeholder="Answer or definition"
                      className="mt-1 resize-none"
                      rows={2}
                    />
                  </div>
                  <div>
                    <Label htmlFor={`image-${index}`}>Image (optional)</Label>
                    <div className="mt-2 space-y-2">
                      <Input
                        id={`image-${index}`}
                        type="file"
                        accept="image/*"
                        onChange={(e) => {
                          handleImageUpload(index, e.target.files?.[0]);
                          e.target.value = '';
                        }}
                      />
                      {card.image && (
                        <div className="relative w-full rounded-lg border border-gray-200 dark:border-gray-700 p-2">
                          <img
                            src={card.image}
                            alt={`Card ${index + 1} preview`}
                            className="w-full h-36 object-cover rounded-md"
                          />
                          <Button
                            type="button"
                            variant="destructive"
                            size="sm"
                            onClick={() => handleRemoveImage(index)}
                            className="absolute top-3 right-3 h-7 px-2"
                          >
                            <X className="w-3 h-3 mr-1" />
                            Remove
                          </Button>
                        </div>
                      )}
                      {!card.image && (
                        <div className="flex items-center gap-2 text-sm text-gray-500 dark:text-gray-400">
                          <ImagePlus className="w-4 h-4" />
                          Add an image for this card.
                        </div>
                      )}
                    </div>
                  </div>
                </div>
              </Card>
            ))}
          </div>
        </div>
      </div>
    </div>
  );
}
