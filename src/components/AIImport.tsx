import { useState, useRef } from 'react';
import { ArrowLeft, Upload, Camera, FileText, Sparkles, Loader2 } from 'lucide-react';
import { Button } from './ui/button';
import { Card } from './ui/card';
import { Badge } from './ui/badge';
import { toast } from 'sonner@2.0.3';

interface AIImportProps {
  isPremium: boolean;
  onComplete: (cards: Array<{ front: string; back: string }>) => void;
  onCancel: () => void;
  onShowPaywall: () => void;
}

export function AIImport({ isPremium, onComplete, onCancel, onShowPaywall }: AIImportProps) {
  const [isProcessing, setIsProcessing] = useState(false);
  const [selectedFile, setSelectedFile] = useState<File | null>(null);
  const fileInputRef = useRef<HTMLInputElement>(null);
  const cameraInputRef = useRef<HTMLInputElement>(null);

  const handleFileSelect = (event: React.ChangeEvent<HTMLInputElement>) => {
    const file = event.target.files?.[0];
    if (file) {
      setSelectedFile(file);
    }
  };

  const handleProcess = async () => {
    if (!isPremium) {
      onShowPaywall();
      return;
    }

    if (!selectedFile) {
      toast.error('Please select a file first');
      return;
    }

    setIsProcessing(true);

    // Simulate AI processing
    setTimeout(() => {
      const mockCards = [
        {
          front: 'What is the capital of France?',
          back: 'Paris',
        },
        {
          front: 'What is the largest planet in our solar system?',
          back: 'Jupiter',
        },
        {
          front: 'What is the chemical symbol for water?',
          back: 'H₂O',
        },
        {
          front: 'Who wrote "Romeo and Juliet"?',
          back: 'William Shakespeare',
        },
        {
          front: 'What is the speed of light?',
          back: 'Approximately 299,792,458 meters per second',
        },
      ];

      setIsProcessing(false);
      toast.success(`Generated ${mockCards.length} flashcards!`);
      onComplete(mockCards);
    }, 3000);
  };

  return (
    <div className="min-h-screen bg-white">
      {/* Header */}
      <div className="sticky top-0 bg-white border-b border-gray-200 px-4 py-4 flex items-center gap-3 z-10">
        <Button variant="ghost" size="sm" onClick={onCancel}>
          <ArrowLeft className="w-5 h-5" />
        </Button>
        <h1 className="flex-1 text-gray-900">AI Import</h1>
        {!isPremium && (
          <Badge className="bg-yellow-400 text-yellow-900">Premium</Badge>
        )}
      </div>

      <div className="p-6">
        {/* Premium Notice */}
        {!isPremium && (
          <Card className="p-6 mb-6 bg-gradient-to-r from-purple-50 to-pink-50 border-purple-200">
            <div className="flex items-start gap-3">
              <Sparkles className="w-6 h-6 text-purple-600 flex-shrink-0 mt-1" />
              <div className="flex-1">
                <h3 className="text-gray-900 mb-1">Premium Feature</h3>
                <p className="text-gray-600 mb-3">
                  Upgrade to Premium to generate flashcards from PDFs and images using AI.
                </p>
                <Button
                  onClick={onShowPaywall}
                  size="sm"
                  className="bg-purple-600 hover:bg-purple-700"
                >
                  Upgrade Now
                </Button>
              </div>
            </div>
          </Card>
        )}

        {/* Import Options */}
        <div className="space-y-6">
          <div>
            <h2 className="text-gray-900 mb-3">Choose Import Method</h2>
            <div className="grid gap-3">
              {/* PDF Upload */}
              <Card
                className={`p-6 cursor-pointer transition-all ${
                  !isPremium ? 'opacity-50' : 'hover:shadow-md hover:border-purple-300'
                }`}
                onClick={() => !isPremium ? onShowPaywall() : fileInputRef.current?.click()}
              >
                <div className="flex items-center gap-4">
                  <div className="w-12 h-12 rounded-full bg-blue-100 flex items-center justify-center">
                    <Upload className="w-6 h-6 text-blue-600" />
                  </div>
                  <div className="flex-1">
                    <h3 className="text-gray-900 mb-1">Upload PDF</h3>
                    <p className="text-gray-600 text-sm">
                      Import lecture notes, textbooks, or study materials
                    </p>
                  </div>
                </div>
              </Card>

              {/* Photo Capture */}
              <Card
                className={`p-6 cursor-pointer transition-all ${
                  !isPremium ? 'opacity-50' : 'hover:shadow-md hover:border-purple-300'
                }`}
                onClick={() => !isPremium ? onShowPaywall() : cameraInputRef.current?.click()}
              >
                <div className="flex items-center gap-4">
                  <div className="w-12 h-12 rounded-full bg-pink-100 flex items-center justify-center">
                    <Camera className="w-6 h-6 text-pink-600" />
                  </div>
                  <div className="flex-1">
                    <h3 className="text-gray-900 mb-1">Take Photo</h3>
                    <p className="text-gray-600 text-sm">
                      Capture handwritten notes or whiteboard content
                    </p>
                  </div>
                </div>
              </Card>

              <input
                ref={fileInputRef}
                type="file"
                accept=".pdf"
                onChange={handleFileSelect}
                className="hidden"
              />
              <input
                ref={cameraInputRef}
                type="file"
                accept="image/*"
                capture="environment"
                onChange={handleFileSelect}
                className="hidden"
              />
            </div>
          </div>

          {/* Selected File */}
          {selectedFile && (
            <Card className="p-4 bg-purple-50 border-purple-200">
              <div className="flex items-center gap-3 mb-4">
                <FileText className="w-5 h-5 text-purple-600" />
                <div className="flex-1 min-w-0">
                  <p className="text-gray-900 truncate">{selectedFile.name}</p>
                  <p className="text-sm text-gray-600">
                    {(selectedFile.size / 1024).toFixed(1)} KB
                  </p>
                </div>
              </div>

              <Button
                onClick={handleProcess}
                disabled={isProcessing}
                className="w-full bg-gradient-to-r from-purple-600 to-pink-600 hover:from-purple-700 hover:to-pink-700"
              >
                {isProcessing ? (
                  <>
                    <Loader2 className="w-4 h-4 mr-2 animate-spin" />
                    Processing with AI...
                  </>
                ) : (
                  <>
                    <Sparkles className="w-4 h-4 mr-2" />
                    Generate Flashcards
                  </>
                )}
              </Button>
            </Card>
          )}

          {/* How it works */}
          <Card className="p-6 bg-gray-50">
            <h3 className="text-gray-900 mb-3">How it works</h3>
            <ol className="space-y-2 text-sm text-gray-600">
              <li className="flex gap-2">
                <span className="text-purple-600">1.</span>
                <span>Upload a PDF or take a photo of your notes</span>
              </li>
              <li className="flex gap-2">
                <span className="text-purple-600">2.</span>
                <span>Our AI extracts key concepts and information</span>
              </li>
              <li className="flex gap-2">
                <span className="text-purple-600">3.</span>
                <span>Review and edit the generated flashcards</span>
              </li>
              <li className="flex gap-2">
                <span className="text-purple-600">4.</span>
                <span>Save to a new deck and start studying!</span>
              </li>
            </ol>
          </Card>
        </div>
      </div>
    </div>
  );
}
